"use client";

import { NumericFormat } from "react-number-format";

import TextField from "@mui/material/TextField";

interface NeoCurrencyInputProps {
  label: string;
  value: number | undefined;
  onValueChange: (value: number | undefined) => void;
  error?: boolean;
  helperText?: string;
  name?: string;
  required?: boolean;
  autoFocus?: boolean;
  disabled?: boolean;
}

export function NeoCurrencyInput({
  label,
  value,
  onValueChange,
  error = false,
  helperText,
  name = "amount",
  required = false,
  autoFocus = false,
  disabled = false,
}: NeoCurrencyInputProps) {
  return (
    <NumericFormat
      value={value ?? ""}
      onValueChange={(values) => {
        const parsed = values.floatValue;
        onValueChange(parsed === undefined || Number.isNaN(parsed) ? undefined : Math.trunc(parsed));
      }}
      thousandSeparator="."
      decimalSeparator=","
      decimalScale={0}
      allowNegative={false}
      prefix="Rp "
      customInput={TextField}
      label={label}
      name={name}
      required={required}
      autoFocus={autoFocus}
      disabled={disabled}
      error={error}
      helperText={helperText}
      fullWidth
      slotProps={{ htmlInput: { inputMode: "numeric", style: { fontVariantNumeric: "tabular-nums" } } }}
    />
  );
}
