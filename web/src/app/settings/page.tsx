"use client";

import { useEffect, useRef, useState } from "react";

import NextLink from "next/link";
import { useRouter } from "next/navigation";

import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Link from "@mui/material/Link";
import Skeleton from "@mui/material/Skeleton";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { NeoModal } from "@/components/common/NeoModal";
import { NeoPasswordField } from "@/components/common/NeoPasswordField";
import { NotificationPreferencesCard } from "@/components/settings/NotificationPreferencesCard";
import { deleteAccount, exportAccountData, exportBudgetCsv } from "@/lib/api/accountApi";
import { changePassword } from "@/lib/api/authApi";
import { listBudgets } from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { isUnauthorizedError, useMe } from "@/lib/hooks/useMe";
import { useThemeStore } from "@/lib/stores/useThemeStore";
import { downloadBlob, formatCompactDate, formatIDR, todayLocalDate } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";
import { currentLoginPath } from "@/lib/utils/authRedirect";

const passwordSchema = z
  .object({
    currentPassword: z.string().min(1, "Kata sandi saat ini wajib diisi."),
    newPassword: z
      .string()
      .min(12, "Kata sandi baru minimal 12 karakter.")
      .max(128, "Kata sandi baru maksimal 128 karakter.")
      .regex(/[A-Za-z]/, "Kata sandi baru harus memuat huruf.")
      .regex(/[0-9]/, "Kata sandi baru harus memuat angka."),
    confirmPassword: z.string().min(1, "Ulangi kata sandi baru."),
  })
  .refine((values) => values.newPassword === values.confirmPassword, {
    message: "Ulangi kata sandi baru yang sama.",
    path: ["confirmPassword"],
  });

type PasswordValues = z.infer<typeof passwordSchema>;

const SETTINGS_SECTIONS = [
  { id: "tampilan", label: "Tampilan" },
  { id: "ekspor", label: "Ekspor data" },
  { id: "keamanan", label: "Ganti kata sandi" },
  { id: "notifikasi", label: "Notifikasi & pengingat" },
  { id: "hapus-akun", label: "Hapus akun" },
] as const;

export default function SettingsPage() {
  const router = useRouter();
  const theme = useTheme();
  const activeYellow =
    theme.palette.mode === "dark" ? tokens.colors.yellow.dark : tokens.colors.yellow.light;
  const queryClient = useQueryClient();
  const { preference, setPreference } = useThemeStore();
  const me = useMe();
  const isClient = useIsClient();
  const [notice, setNotice] = useState<string | null>(null);
  const [exportError, setExportError] = useState<string | null>(null);
  const [passwordError, setPasswordError] = useState<string | null>(null);
  const [passwordSuccess, setPasswordSuccess] = useState<string | null>(null);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deletePassword, setDeletePassword] = useState("");
  const [deleteConfirmText, setDeleteConfirmText] = useState("");
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [activeSection, setActiveSection] = useState<string>(SETTINGS_SECTIONS[0].id);
  const hashTargetRef = useRef<string | null>(null);

  useEffect(() => {
    if (me.isError && isUnauthorizedError(me.error)) {
      router.replace(currentLoginPath());
    }
  }, [me.isError, me.error, router]);

  useEffect(() => {
    if (!me.data) {
      return;
    }
    const updateActiveSection = () => {
      if (hashTargetRef.current) {
        return;
      }
      if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2) {
        setActiveSection(SETTINGS_SECTIONS[SETTINGS_SECTIONS.length - 1].id);
        return;
      }
      const anchor = window.innerWidth >= 1200 ? 100 : 150;
      let current: string = SETTINGS_SECTIONS[0].id;
      let closestDistance = Number.POSITIVE_INFINITY;
      for (const section of SETTINGS_SECTIONS) {
        const element = document.getElementById(section.id);
        if (!element) {
          continue;
        }
        const distance = Math.abs(element.getBoundingClientRect().top - anchor);
        if (distance < closestDistance) {
          closestDistance = distance;
          current = section.id;
        }
      }
      setActiveSection((previous) => (previous === current ? previous : current));
    };
    updateActiveSection();
    window.addEventListener("scroll", updateActiveSection, { passive: true });
    window.addEventListener("resize", updateActiveSection);
    return () => {
      window.removeEventListener("scroll", updateActiveSection);
      window.removeEventListener("resize", updateActiveSection);
    };
  }, [me.data]);

  useEffect(() => {
    if (!me.data) {
      return;
    }
    const nav = document.getElementById("settings-section-nav");
    const activeLink = nav?.querySelector<HTMLElement>(`a[href="#${activeSection}"]`);
    if (!nav || !activeLink || window.innerWidth >= 1200) {
      return;
    }
    const target = Math.max(0, activeLink.offsetLeft - (nav.clientWidth - activeLink.offsetWidth) / 2);
    const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    nav.scrollTo({ left: target, behavior: prefersReducedMotion ? "auto" : "smooth" });
  }, [activeSection, me.data]);

  useEffect(() => {
    if (!me.data) {
      return;
    }
    const getExpectedMargin = () => (window.innerWidth >= 1200 ? 88 : 132);
    const scrollToTarget = (id: string) => {
      const element = document.getElementById(id);
      if (!element) {
        return;
      }
      element.scrollIntoView({ behavior: "auto", block: "start" });
      setActiveSection(id);
    };
    let clearTimer: number | null = null;
    const scheduleClear = () => {
      if (clearTimer !== null) {
        window.clearTimeout(clearTimer);
      }
      clearTimer = window.setTimeout(() => {
        hashTargetRef.current = null;
        clearTimer = null;
      }, 1500);
    };
    const applyHash = () => {
      const id = decodeURIComponent(window.location.hash.replace(/^#/, ""));
      if (!id || !SETTINGS_SECTIONS.some((section) => section.id === id)) {
        return;
      }
      hashTargetRef.current = id;
      setActiveSection(id);
      scheduleClear();
      window.requestAnimationFrame(() => {
        if (hashTargetRef.current === id) {
          scrollToTarget(id);
        }
      });
    };
    const handleUserScroll = () => {
      hashTargetRef.current = null;
      if (clearTimer !== null) {
        window.clearTimeout(clearTimer);
        clearTimer = null;
      }
    };
    const main = document.getElementById("konten-utama");
    const observer = new ResizeObserver(() => {
      const id = hashTargetRef.current;
      if (!id) {
        return;
      }
      const element = document.getElementById(id);
      if (!element) {
        return;
      }
      if (Math.abs(element.getBoundingClientRect().top - getExpectedMargin()) > 8) {
        scrollToTarget(id);
      } else {
        setActiveSection(id);
      }
    });
    if (main) {
      observer.observe(main);
    }
    for (const section of SETTINGS_SECTIONS) {
      const element = document.getElementById(section.id);
      if (element) {
        observer.observe(element);
      }
    }
    applyHash();
    window.addEventListener("wheel", handleUserScroll, { passive: true });
    window.addEventListener("touchstart", handleUserScroll, { passive: true });
    window.addEventListener("keydown", handleUserScroll);
    window.addEventListener("hashchange", applyHash);
    return () => {
      observer.disconnect();
      window.removeEventListener("wheel", handleUserScroll);
      window.removeEventListener("touchstart", handleUserScroll);
      window.removeEventListener("keydown", handleUserScroll);
      window.removeEventListener("hashchange", applyHash);
      if (clearTimer !== null) {
        window.clearTimeout(clearTimer);
      }
    };
  }, [me.data]);

  const budgetsQuery = useQuery({
    queryKey: ["budgets"],
    queryFn: listBudgets,
    enabled: Boolean(me.data),
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<PasswordValues>({
    resolver: zodResolver(passwordSchema),
    defaultValues: { currentPassword: "", newPassword: "", confirmPassword: "" },
  });

  const submitPassword = handleSubmit(async (values) => {
    setPasswordError(null);
    setPasswordSuccess(null);
    try {
      const result = await changePassword(values.currentPassword, values.newPassword);
      setPasswordSuccess(result.message);
      reset();
    } catch (error) {
      setPasswordError(getErrorMessage(error));
    }
  });

  const handleExportJson = async () => {
    setExportError(null);
    try {
      const data = await exportAccountData();
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
      const filename = `paymanesaymane-backup-${todayLocalDate()}.json`;
      downloadBlob(blob, filename);
      setNotice(`Cadangan JSON diunduh: ${filename}`);
    } catch (error) {
      setExportError(getErrorMessage(error));
    }
  };

  const handleExportCsv = async (budgetId: string) => {
    setExportError(null);
    try {
      const blob = await exportBudgetCsv(budgetId);
      const filename = `budget-${budgetId}.csv`;
      downloadBlob(blob, filename);
      setNotice(`CSV anggaran diunduh: ${filename}`);
    } catch (error) {
      setExportError(getErrorMessage(error));
    }
  };

  const handleDeleteAccount = async () => {
    if (deleteConfirmText !== "HAPUS" || deletePassword.length === 0) {
      return;
    }
    setDeleting(true);
    setDeleteError(null);
    try {
      await deleteAccount(deletePassword);
      queryClient.clear();
      window.localStorage.removeItem("pmsm_selected_budget");
      router.replace("/");
    } catch (error) {
      setDeleteError(getErrorMessage(error));
      setDeleting(false);
    }
  };

  if (me.isLoading) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 900, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Skeleton variant="rounded" height={140} />
        <Skeleton variant="rounded" height={220} sx={{ mt: 2.5 }} />
      </Box>
    );
  }

  if (!me.data) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 900, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Typography variant="body1" color="text.secondary">
          Mengarahkan ke halaman masuk...
        </Typography>
      </Box>
    );
  }

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 3, md: 4 }, pb: 3, display: "grid", gap: 2.5, gridTemplateColumns: "minmax(0, 1fr)" }}
    >
      <Box>
        <Typography variant="overline" color="text.secondary">
          AKUN
        </Typography>
        <Typography component="h1" variant="h2">
          Setelan
        </Typography>
        <Typography
          variant="body2"
          color="text.secondary"
          sx={{ mt: 0.5, maxWidth: "100%", overflowWrap: "anywhere" }}
        >
          Masuk sebagai {me.data.email}
        </Typography>
      </Box>

      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", lg: "220px minmax(0, 1fr)" },
          gap: 3,
          alignItems: "start",
        }}
      >
        <Box
          component="nav"
          id="settings-section-nav"
          aria-label="Bagian pengaturan"
          sx={{
            display: "flex",
            flexDirection: { xs: "row", lg: "column" },
            alignItems: { lg: "stretch" },
            gap: 1,
            overflowX: { xs: "auto", lg: "visible" },
            position: "sticky",
            top: { xs: 63, lg: 88 },
            zIndex: { xs: 5, lg: "auto" },
            py: { xs: 0.5, lg: 0 },
            backgroundColor: "background.default",
          }}
        >
          {SETTINGS_SECTIONS.map((section) => {
            const isActive = activeSection === section.id;
            return (
              <Link
                key={section.id}
                component={NextLink}
                href={`#${section.id}`}
                underline="none"
                aria-current={isActive ? "location" : undefined}
                onClick={() => setActiveSection(section.id)}
                sx={{
                  display: "flex",
                  alignItems: "center",
                  flexShrink: 0,
                  whiteSpace: "nowrap",
                  minHeight: 44,
                  px: 1.5,
                  border: "2px solid",
                  borderColor: "text.primary",
                  borderRadius: "10px",
                  color: isActive ? ON_COLOR_INK : "text.primary",
                  fontWeight: isActive ? 900 : 700,
                  backgroundColor: isActive ? activeYellow : "background.paper",
                  boxShadow: isActive ? tokens.shadows.xs : "none",
                  "&:hover": { backgroundColor: isActive ? activeYellow : "action.hover" },
                }}
              >
                {section.label}
              </Link>
            );
          })}
        </Box>

        <Box sx={{ display: "grid", gap: 2.5, minWidth: 0 }}>
      <NeoCard id="tampilan" sx={{ p: 2.5, scrollMarginTop: { xs: 132, lg: 88 } }}>
        <Typography component="h2" variant="h3" sx={{ fontSize: "1.25rem" }}>
          Tampilan
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
          Pilih tema terang, gelap, atau ikuti perangkat. Mode gelap memakai warna lebih gelap dengan kontras yang
          sama.
        </Typography>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
          {(
            [
              { value: "light", label: "Terang" },
              { value: "dark", label: "Gelap" },
              { value: "system", label: "Ikuti sistem" },
            ] as const
          ).map((option) => (
            <NeoButton
              key={option.value}
              tone={isClient && preference === option.value ? "secondary" : "outline"}
              size="small"
              aria-pressed={isClient && preference === option.value}
              onClick={() => setPreference(option.value)}
            >
              {option.label}
            </NeoButton>
          ))}
        </Box>
      </NeoCard>

      <NeoCard id="ekspor" sx={{ p: 2.5, scrollMarginTop: { xs: 132, lg: 88 } }}>
        <Typography component="h2" variant="h3" sx={{ fontSize: "1.25rem" }}>
          Ekspor data
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
          Cadangan JSON memuat profil, anggaran, pengeluaran, tutup buku, komitmen, target, setoran, riwayat impor, dan
          preferensi notifikasi. CSV per anggaran memuat kolom tanggal, kategori, nominal, dan catatan.
        </Typography>
        {notice ? (
          <Alert severity="success" role="status" onClose={() => setNotice(null)} sx={{ mb: 1.5 }}>
            {notice}
          </Alert>
        ) : null}
        {exportError ? (
          <Alert severity="error" role="alert" sx={{ mb: 1.5 }}>
            {exportError}
          </Alert>
        ) : null}
        <Box sx={{ display: "grid", gap: 1.25 }}>
          <Box>
            <NeoButton tone="secondary" size="small" onClick={() => void handleExportJson()}>
              Unduh Cadangan JSON
            </NeoButton>
          </Box>
          {budgetsQuery.isLoading ? <Skeleton variant="rounded" height={44} /> : null}
          {budgetsQuery.data?.map((budget) => (
            <Box
              key={budget.id}
              sx={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                gap: 1.5,
                flexWrap: "wrap",
                border: "2px solid",
                borderColor: "text.primary",
                borderRadius: "12px",
                p: 1.25,
              }}
            >
              <Box sx={{ minWidth: 0, flex: "1 1 200px" }}>
                <Typography variant="body2" sx={{ fontWeight: 800, overflowWrap: "anywhere" }}>
                  {budget.name}
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ overflowWrap: "anywhere" }}>
                  {formatCompactDate(budget.startDate)}–{formatCompactDate(budget.endDate)} · {formatIDR(budget.amount)}
                </Typography>
              </Box>
              <NeoButton tone="outline" size="small" sx={{ flexShrink: 0 }} onClick={() => void handleExportCsv(budget.id)}>
                Unduh CSV
              </NeoButton>
            </Box>
          ))}
        </Box>
      </NeoCard>

      <NeoCard id="keamanan" sx={{ p: 2.5, scrollMarginTop: { xs: 132, lg: 88 } }}>
        <Typography component="h2" variant="h3" sx={{ fontSize: "1.25rem" }}>
          Ganti kata sandi
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
          Sesi di perangkat lain akan dicabut setelah kata sandi berubah.
        </Typography>
        {passwordError ? (
          <Alert severity="error" role="alert" sx={{ mb: 1.5 }}>
            {passwordError}
          </Alert>
        ) : null}
        {passwordSuccess ? (
          <Alert severity="success" role="status" sx={{ mb: 1.5 }}>
            {passwordSuccess}
          </Alert>
        ) : null}
        <Box component="form" noValidate onSubmit={submitPassword} sx={{ display: "grid", gap: 1.75, maxWidth: 480 }}>
          <NeoPasswordField
            label="Kata sandi saat ini"
            autoComplete="current-password"
            {...register("currentPassword")}
            error={Boolean(errors.currentPassword)}
            helperText={errors.currentPassword?.message}
          />
          <NeoPasswordField
            label="Kata sandi baru"
            autoComplete="new-password"
            {...register("newPassword")}
            error={Boolean(errors.newPassword)}
            helperText={errors.newPassword?.message ?? "Minimal 12 karakter, memuat huruf dan angka."}
          />
          <NeoPasswordField
            label="Ulangi kata sandi baru"
            autoComplete="new-password"
            {...register("confirmPassword")}
            error={Boolean(errors.confirmPassword)}
            helperText={errors.confirmPassword?.message}
          />
          <Box>
            <NeoButton type="submit" tone="secondary" disabled={isSubmitting}>
              {isSubmitting ? "Menyimpan..." : "Simpan Kata Sandi"}
            </NeoButton>
          </Box>
        </Box>
      </NeoCard>

      <Box id="notifikasi" sx={{ scrollMarginTop: { xs: 132, lg: 88 } }}>
        <NotificationPreferencesCard />
      </Box>

      <NeoCard id="hapus-akun" tone="coral" sx={{ p: 2.5, scrollMarginTop: { xs: 132, lg: 88 } }}>
        <Typography component="h2" variant="h3" sx={{ fontSize: "1.25rem" }}>
          Hapus akun
        </Typography>
        <Typography variant="body2" sx={{ mt: 0.5, mb: 1.5 }}>
          Menghapus akun akan menghapus seluruh anggaran, pengeluaran, dan tutup buku secara permanen. Ekspor datamu
          lebih dulu jika masih diperlukan.
        </Typography>
        <NeoButton
          tone="outline"
          size="small"
          onClick={() => {
            setDeletePassword("");
            setDeleteConfirmText("");
            setDeleteError(null);
            setDeleteOpen(true);
          }}
        >
          Hapus Akun
        </NeoButton>
      </NeoCard>
        </Box>
      </Box>

      <NeoModal
        open={deleteOpen}
        title="Hapus akun secara permanen?"
        onClose={() => {
          if (!deleting) {
            setDeleteOpen(false);
            setDeleteError(null);
            setDeletePassword("");
            setDeleteConfirmText("");
          }
        }}
        maxWidth="xs"
        actions={
          <>
            <NeoButton
              tone="outline"
              onClick={() => {
                setDeleteOpen(false);
                setDeleteError(null);
                setDeletePassword("");
                setDeleteConfirmText("");
              }}
              disabled={deleting}
            >
              Batal
            </NeoButton>
            <NeoButton
              tone="danger"
              onClick={() => void handleDeleteAccount()}
              disabled={deleting || deleteConfirmText !== "HAPUS" || deletePassword.length === 0}
            >
              {deleting ? "Menghapus..." : "Hapus Akun Permanen"}
            </NeoButton>
          </>
        }
      >
        {deleteError ? (
          <Alert severity="error" role="alert" sx={{ mb: 1.5 }}>
            {deleteError}
          </Alert>
        ) : null}
        <Box sx={{ display: "grid", gap: 1.5 }}>
          <NeoPasswordField
            label="Kata sandi saat ini"
            autoComplete="current-password"
            value={deletePassword}
            onChange={(event) => setDeletePassword(event.target.value)}
            required
          />
          <TextField
            label="Ketik HAPUS untuk konfirmasi"
            value={deleteConfirmText}
            onChange={(event) => setDeleteConfirmText(event.target.value)}
            helperText="Tindakan ini permanen dan tidak bisa dibatalkan."
            autoComplete="off"
            required
          />
        </Box>
      </NeoModal>
    </Box>
  );
}
