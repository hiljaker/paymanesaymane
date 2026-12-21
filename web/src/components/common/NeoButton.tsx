"use client";

import type { ButtonProps } from "@mui/material/Button";
import Button from "@mui/material/Button";

export type ButtonTone = "primary" | "secondary" | "danger" | "outline" | "ghost" | "dark";

interface NeoButtonProps extends Omit<ButtonProps, "variant" | "color"> {
  tone?: ButtonTone;
}

export function NeoButton({ tone = "primary", sx, ...props }: NeoButtonProps) {
  const variant = tone === "outline" ? "outlined" : tone === "ghost" ? "text" : "contained";
  const color = tone === "secondary" ? "secondary" : tone === "danger" ? "error" : "primary";
  const darkSx =
    tone === "dark"
      ? {
          "&.MuiButton-contained.MuiButton-colorPrimary": {
            backgroundColor: "#000000",
            color: "#FFFFFF",
            borderColor: "#000000",
            "&:hover": { backgroundColor: "#222222" },
          },
        }
      : undefined;

  return <Button variant={variant} color={color} sx={[darkSx, ...(Array.isArray(sx) ? sx : [sx])]} {...props} />;
}
