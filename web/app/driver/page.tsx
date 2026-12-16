import { MapPageShell } from "@/components/MapPageShell";

export default function DriverPage() {
  return (
    <MapPageShell
      role="Driver"
      title="Driver Map"
      description="View your current area centered on your browser location, with Sylhet as fallback."
      showDriverPanel
    />
  );
}
