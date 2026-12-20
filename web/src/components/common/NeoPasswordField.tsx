"use client";

import { useState } from "react";

import VisibilityOutlinedIcon from "@mui/icons-material/VisibilityOutlined";
import VisibilityOffOutlinedIcon from "@mui/icons-material/VisibilityOffOutlined";
import IconButton from "@mui/material/IconButton";
import InputAdornment from "@mui/material/InputAdornment";
import TextField, { type TextFieldProps } from "@mui/material/TextField";

interface NeoPasswordFieldProps extends Omit<TextFieldProps, "type"> {
  showLabel?: string;
  hideLabel?: string;
}

export function NeoPasswordField({
  showLabel = "Tampilkan kata sandi",
  hideLabel = "Sembunyikan kata sandi",
  ...props
}: NeoPasswordFieldProps) {
  const [visible, setVisible] = useState(false);
  const inputSlot = props.slotProps && "input" in props.slotProps ? props.slotProps.input : undefined;
  const helperSlot =
    props.slotProps && "formHelperText" in props.slotProps ? props.slotProps.formHelperText : undefined;
  return (
    <TextField
      {...props}
      type={visible ? "text" : "password"}
      slotProps={{
        ...props.slotProps,
        input: {
          ...inputSlot,
          endAdornment: (
            <InputAdornment position="end">
              <IconButton
                size="small"
                aria-label={visible ? hideLabel : showLabel}
                aria-pressed={visible}
                onClick={() => setVisible((value) => !value)}
                edge="end"
                sx={{
                  width: 44,
                  height: 44,
                  marginRight: -1,
                  border: "none",
                  boxShadow: "none",
                  backgroundColor: "transparent",
                  "&:hover": {
                    transform: "none",
                    boxShadow: "none",
                    backgroundColor: "action.hover",
                  },
                  "&:active": { transform: "none", boxShadow: "none" },
                }}
              >
                {visible ? <VisibilityOffOutlinedIcon fontSize="small" /> : <VisibilityOutlinedIcon fontSize="small" />}
              </IconButton>
            </InputAdornment>
          ),
        },
        formHelperText: {
          ...helperSlot,
          ...(props.error ? { role: "alert" } : {}),
        },
      }}
    />
  );
}
