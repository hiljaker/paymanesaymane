import Box from "@mui/material/Box";

import { LandingHero } from "@/components/landing/LandingHero";
import { LandingMechanics } from "@/components/landing/LandingMechanics";
import { LandingRhythm } from "@/components/landing/LandingRhythm";

export default function LandingPage() {
  return (
    <Box component="main" id="konten-utama">
      <LandingHero />
      <LandingMechanics />
      <LandingRhythm />
    </Box>
  );
}
