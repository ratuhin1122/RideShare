package main

import (
	"context"
	"log"
	"math"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/ratuhin1122/RideShare/services/driver/gen/driverv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const defaultListenAddress = ":50052"

type driverServer struct {
	driverv1.UnimplementedDriverServiceServer
	mu      sync.RWMutex
	drivers map[string]*driverv1.Driver
}

func newDriverServer() *driverServer {
	return &driverServer{
		drivers: make(map[string]*driverv1.Driver),
	}
}

func cloneDriver(driver *driverv1.Driver) *driverv1.Driver {
	if driver == nil {
		return nil
	}
	return &driverv1.Driver{
		Id:        driver.Id,
		Name:      driver.Name,
		CarType:   driver.CarType,
		Latitude:  driver.Latitude,
		Longitude: driver.Longitude,
		Available: driver.Available,
	}
}

func validCarType(carType driverv1.CarType) bool {
	return carType == driverv1.CarType_CAR_TYPE_SEDAN ||
		carType == driverv1.CarType_CAR_TYPE_SUV ||
		carType == driverv1.CarType_CAR_TYPE_VAN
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

func (s *driverServer) RegisterDriver(ctx context.Context, req *driverv1.RegisterDriverRequest) (*driverv1.Driver, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "register request is required")
	}
	if strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver ID is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver name is required")
	}
	if !validCarType(req.CarType) {
		return nil, status.Error(codes.InvalidArgument, "a supported car type is required")
	}
	if !validCoordinate(req.Latitude, req.Longitude) {
		return nil, status.Error(codes.InvalidArgument, "a valid location is required")
	}

	driver := &driverv1.Driver{
		Id:        strings.TrimSpace(req.Id),
		Name:      strings.TrimSpace(req.Name),
		CarType:   req.CarType,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Available: true,
	}

	s.mu.Lock()
	s.drivers[driver.Id] = cloneDriver(driver)
	s.mu.Unlock()
	return cloneDriver(driver), nil
}

func (s *driverServer) RemoveDriver(ctx context.Context, req *driverv1.RemoveDriverRequest) (*driverv1.RemoveDriverResponse, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(codes.InvalidArgument, "driver ID is required")
	}

	s.mu.Lock()
	_, existed := s.drivers[strings.TrimSpace(req.Id)]
	if existed {
		delete(s.drivers, strings.TrimSpace(req.Id))
	}
	s.mu.Unlock()
	return &driverv1.RemoveDriverResponse{Removed: existed}, nil
}

func (s *driverServer) FindAvailableDrivers(ctx context.Context, req *driverv1.FindAvailableDriversRequest) (*driverv1.FindAvailableDriversResponse, error) {
	if req == nil || !validCarType(req.CarType) {
		return nil, status.Error(codes.InvalidArgument, "a supported car type is required")
	}

	s.mu.RLock()
	drivers := make([]*driverv1.Driver, 0)
	for _, driver := range s.drivers {
		if driver.Available && driver.CarType == req.CarType {
			drivers = append(drivers, cloneDriver(driver))
		}
	}
	s.mu.RUnlock()

	return &driverv1.FindAvailableDriversResponse{Drivers: drivers}, nil
}

func main() {
	listenAddress := strings.TrimSpace(os.Getenv("GRPC_LISTEN_ADDRESS"))
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}

	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	driverv1.RegisterDriverServiceServer(grpcServer, newDriverServer())

	log.Printf("driver service listening on %s", listenAddress)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
