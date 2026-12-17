import { MapPageShell } from "@/components/MapPageShell";

export default function RiderPage() {
  return (
    <MapPageShell
      role="Rider"
      title="Rider Map"
      description="Choose a destination by clicking the map. Your pickup location is marked automatically."
      enableDestinationSelection
      showRiderPanel
    />
  );
}
