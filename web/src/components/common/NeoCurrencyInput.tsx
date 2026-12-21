"use client";

import type { Ref } from "react";

import { NumericFormat } from "react-number-format";

import InputAdornment from "@mui/material/InputAdornment";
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
  inputRef?: Ref<HTMLInputElement>;
  onBlur?: () => void;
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
  inputRef,
  onBlur,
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
      placeholder="0"
      customInput={TextField}
      label={label}
      name={name}
      required={required}
      autoFocus={autoFocus}
      disabled={disabled}
      error={error}
      helperText={helperText}
      fullWidth
      onBlur={onBlur}
      slotProps={{
        input:
          value === undefined
            ? {
                startAdornment: (
                  <InputAdornment position="start" sx={{ mr: 0.5 }}>
                    Rp
                  </InputAdornment>
                ),
              }
            : undefined,
        htmlInput: { ref: inputRef, inputMode: "numeric", style: { fontVariantNumeric: "tabular-nums" } },
        formHelperText: { role: error ? "alert" : undefined },
      }}
    />
  );
}
