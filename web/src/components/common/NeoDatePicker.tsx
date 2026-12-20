"use client";

import TextField from "@mui/material/TextField";

interface NeoDatePickerProps {
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  name?: string;
  error?: boolean;
  helperText?: string;
  required?: boolean;
  min?: string;
  max?: string;
  disabled?: boolean;
}

export function NeoDatePicker({
  label,
  value,
  onValueChange,
  name = "date",
  error = false,
  helperText,
  required = false,
  min,
  max,
  disabled = false,
}: NeoDatePickerProps) {
  return (
    <TextField
      type="date"
      label={label}
      name={name}
      value={value}
      onChange={(event) => onValueChange(event.target.value)}
      error={error}
      helperText={helperText}
      required={required}
      disabled={disabled}
      fullWidth
      slotProps={{ inputLabel: { shrink: true }, htmlInput: { min, max } }}
    />
  );
}
