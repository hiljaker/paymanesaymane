"use client";

import type { ReactNode } from "react";
import { useId } from "react";

import CloseIcon from "@mui/icons-material/Close";
import Box from "@mui/material/Box";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";

interface NeoModalProps {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
  actions?: ReactNode;
  maxWidth?: "xs" | "sm" | "md";
  closeLabel?: string;
  fullScreenOnMobile?: boolean;
  /** Cegah tutup tak sengaja lewat backdrop/Escape saat form berisi input; tombol Batal dan X tetap menutup. */
  preventAccidentalClose?: boolean;
  contentRegionLabel?: string;
}

export function NeoModal({
  open,
  title,
  onClose,
  children,
  actions,
  maxWidth = "sm",
  closeLabel = "Tutup dialog",
  fullScreenOnMobile = false,
  preventAccidentalClose = false,
  contentRegionLabel,
}: NeoModalProps) {
  const theme = useTheme();
  const isCompact = useMediaQuery(theme.breakpoints.down("sm"));
  const isFullScreen = fullScreenOnMobile && isCompact;
  const titleId = useId();
  return (
    <Dialog
      open={open}
      onClose={(_event, reason) => {
        if (
          preventAccidentalClose &&
          (reason === "backdropClick" || reason === "escapeKeyDown")
        ) {
          return;
        }
        onClose();
      }}
      fullWidth
      maxWidth={maxWidth}
      fullScreen={isFullScreen}
      aria-labelledby={titleId}
      slotProps={{
        paper: isFullScreen
          ? {
              sx: {
                m: 0,
                maxWidth: "none",
                width: "100%",
                height: "100%",
                maxHeight: "none",
                borderRadius: 0,
                border: "none",
                boxShadow: "none",
                "& .MuiDialogTitle-root": {
                  px: 2,
                  pt: 1.5,
                  pb: 1,
                },
                "& .MuiDialogActions-root": {
                  borderTop: "1.5px solid",
                  borderColor: "divider",
                  px: 2,
                  pt: 1.25,
                  pb: 1.5,
                  gap: 1,
                },
              },
            }
          : undefined,
      }}
    >
      <DialogTitle id={titleId} sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 2 }}>
        <Typography component="span" variant="h3" sx={{ fontSize: "1.25rem" }}>
          {title}
        </Typography>
        <IconButton aria-label={closeLabel} onClick={onClose} size="small">
          <CloseIcon fontSize="small" />
        </IconButton>
      </DialogTitle>
      <DialogContent
        tabIndex={contentRegionLabel ? 0 : undefined}
        role={contentRegionLabel ? "region" : undefined}
        aria-label={contentRegionLabel}
        sx={
          contentRegionLabel
            ? {
                ...(isFullScreen ? { px: 2 } : {}),
                "&:focus-visible": { outline: "3px solid", outlineColor: "text.primary", outlineOffset: "-2px" },
              }
            : isFullScreen
              ? { px: 2 }
              : undefined
        }
      >
        <Box sx={{ pt: { xs: 1.5, sm: 2.5 } }}>{children}</Box>
      </DialogContent>
      {actions ? <DialogActions>{actions}</DialogActions> : null}
    </Dialog>
  );
}
