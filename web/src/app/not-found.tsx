import type { Metadata } from "next";

import { NotFoundView } from "@/components/layout/NotFoundView";

export const metadata: Metadata = {
  title: "Halaman tidak ditemukan — PayManeSayMane",
};

export default function NotFound() {
  return <NotFoundView />;
}
