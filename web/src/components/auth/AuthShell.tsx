import type { ReactNode } from "react";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoCard } from "@/components/common/NeoCard";

interface AuthShellProps {
  title: string;
  description?: string;
  children: ReactNode;
}

export function AuthShell({ title, description, children }: AuthShellProps) {
  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{
        maxWidth: 480,
        mx: "auto",
        px: { xs: 2, sm: 3 },
        py: { xs: 4, sm: 7 },
      }}
    >
      <Typography variant="overline" color="text.secondary" sx={{ display: "block", mb: 1 }}>
        PAYMANESAYMANE
      </Typography>
      <NeoCard sx={{ p: { xs: 2.5, sm: 4 } }}>
        <Typography component="h1" variant="h2" sx={{ fontSize: { xs: "1.7rem", sm: "2rem" } }}>
          {title}
        </Typography>
        {description ? (
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1, mb: 3 }}>
            {description}
          </Typography>
        ) : (
          <Box sx={{ mb: 3 }} />
        )}
        {children}
      </NeoCard>
    </Box>
  );
}
