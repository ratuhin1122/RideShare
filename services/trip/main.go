package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ratuhin1122/RideShare/services/trip/gen/tripv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultListenAddress = ":50051"
	defaultOSRMBaseURL   = "https://router.project-osrm.org"
)

type osrmResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Routes  []struct {
		Distance float64 `json:"distance"`
		Duration float64 `json:"duration"`
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"routes"`
}

type tripServer struct {
	tripv1.UnimplementedTripServiceServer
	osrmBaseURL string
	httpClient  *http.Client
}

func newTripServer(osrmBaseURL string, httpClient *http.Client) *tripServer {
	return &tripServer{
		osrmBaseURL: strings.TrimRight(osrmBaseURL, "/"),
		httpClient:  httpClient,
	}
}

func (s *tripServer) PreviewTrip(ctx context.Context, req *tripv1.PreviewTripRequest) (*tripv1.PreviewTripResponse, error) {
	if req == nil || req.Pickup == nil || req.Destination == nil {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination are required")
	}
	if !validCoordinate(req.Pickup.Latitude, req.Pickup.Longitude) ||
		!validCoordinate(req.Destination.Latitude, req.Destination.Longitude) {
		return nil, status.Error(codes.InvalidArgument, "pickup and destination must contain valid coordinates")
	}

	routeURL, err := s.routeURL(req.Pickup, req.Destination)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "build OSRM route: %v", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, routeURL, nil)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create OSRM request: %v", err)
	}
	httpReq.Header.Set("Accept", "application/json")

	httpResp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "call OSRM: %v", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, status.Errorf(codes.Unavailable, "OSRM returned HTTP %d", httpResp.StatusCode)
	}

	var osrm osrmResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&osrm); err != nil {
		return nil, status.Errorf(codes.Unavailable, "decode OSRM response: %v", err)
	}
	if osrm.Code != "Ok" {
		message := strings.TrimSpace(osrm.Message)
		if message == "" {
			message = osrm.Code
		}
		return nil, status.Errorf(codes.Unavailable, "OSRM route failed: %s", message)
	}
	if len(osrm.Routes) == 0 {
		return nil, status.Error(codes.Unavailable, "OSRM returned no route")
	}

	route := osrm.Routes[0]
	response := &tripv1.PreviewTripResponse{
		DistanceMeters:  int64(math.Round(route.Distance)),
		DurationSeconds: int64(math.Round(route.Duration)),
		CurrencyCode:    "USD",
		Route:           make([]*tripv1.GeoPoint, 0, len(route.Geometry.Coordinates)),
	}

	for _, coordinate := range route.Geometry.Coordinates {
		if len(coordinate) != 2 {
			continue
		}
		response.Route = append(response.Route, &tripv1.GeoPoint{
			Longitude: coordinate[0],
			Latitude:  coordinate[1],
		})
	}

	return response, nil
}

func (s *tripServer) routeURL(pickup, destination *tripv1.GeoPoint) (string, error) {
	base, err := url.Parse(s.osrmBaseURL)
	if err != nil {
		return "", err
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return "", fmt.Errorf("OSRM base URL must use http or https")
	}

	pickupCoordinate := formatCoordinate(pickup)
	destinationCoordinate := formatCoordinate(destination)
	base.Path = strings.TrimRight(base.Path, "/") +
		"/route/v1/driving/" +
		pickupCoordinate + ";" + destinationCoordinate

	query := base.Query()
	query.Set("overview", "full")
	query.Set("geometries", "geojson")
	base.RawQuery = query.Encode()
	return base.String(), nil
}

func validCoordinate(latitude, longitude float64) bool {
	return !math.IsNaN(latitude) &&
		!math.IsInf(latitude, 0) &&
		!math.IsNaN(longitude) &&
		!math.IsInf(longitude, 0) &&
		latitude >= -90 &&
		latitude <= 90 &&
		longitude >= -180 &&
		longitude <= 180
}

func formatCoordinate(point *tripv1.GeoPoint) string {
	return strconv.FormatFloat(point.Longitude, 'f', 6, 64) +
		"," +
		strconv.FormatFloat(point.Latitude, 'f', 6, 64)
}

func main() {
	listenAddress := strings.TrimSpace(os.Getenv("GRPC_LISTEN_ADDRESS"))
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}

	osrmBaseURL := strings.TrimSpace(os.Getenv("OSRM_BASE_URL"))
	if osrmBaseURL == "" {
		osrmBaseURL = defaultOSRMBaseURL
	}

	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	tripv1.RegisterTripServiceServer(grpcServer, newTripServer(osrmBaseURL, &http.Client{
		Timeout: 10 * time.Second,
	}))

	log.Printf("trip service listening on %s", listenAddress)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
