import type { Metadata } from "next";
import type { ReactNode } from "react";

import "./globals.css";

export const metadata: Metadata = {
  title: "PayManeSayMane — Anggaran Harian Adaptif",
  description:
    "PayManeSayMane menghitung berapa yang aman dibelanjakan hari ini dari anggaran, komitmen, dan pengeluaran aktual.",
  applicationName: "PayManeSayMane",
};

interface RootLayoutProps {
  children: ReactNode;
}

export default function RootLayout({ children }: RootLayoutProps) {
  return (
    <html lang="id">
      <body>{children}</body>
    </html>
  );
}
