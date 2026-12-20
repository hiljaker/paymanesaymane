import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    id: "/",
    name: "PayManeSayMane",
    short_name: "PayManeSayMane",
    description:
      "PayManeSayMane menghitung berapa yang aman dibelanjakan hari ini dari anggaran, komitmen, dan pengeluaran aktual.",
    start_url: "/dashboard",
    scope: "/",
    display: "standalone",
    background_color: "#FFFDF7",
    theme_color: "#FFE15D",
    lang: "id",
    categories: ["finance", "productivity"],
    icons: [
      { src: "/icons/icon-192.png", sizes: "192x192", type: "image/png", purpose: "any" },
      { src: "/icons/icon-512.png", sizes: "512x512", type: "image/png", purpose: "any" },
      { src: "/icons/icon-maskable-512.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
    shortcuts: [
      {
        name: "Catat Pengeluaran",
        short_name: "Catat",
        description: "Buka formulir catat pengeluaran di dashboard.",
        url: "/dashboard?action=record",
        icons: [{ src: "/icons/icon-192.png", sizes: "192x192", type: "image/png" }],
      },
    ],
  };
}
