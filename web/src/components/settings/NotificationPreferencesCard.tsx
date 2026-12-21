"use client";

import { useEffect, useState } from "react";

import { useQuery, useQueryClient } from "@tanstack/react-query";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Checkbox from "@mui/material/Checkbox";
import FormControlLabel from "@mui/material/FormControlLabel";
import MenuItem from "@mui/material/MenuItem";
import Skeleton from "@mui/material/Skeleton";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { getErrorMessage } from "@/lib/api/client";
import {
  getNotificationPreferences,
  getVapidPublicKey,
  sendTestPush,
  subscribePush,
  unsubscribePush,
  updateNotificationPreferences,
} from "@/lib/api/notificationApi";
import type { NotificationPreferences } from "@/types/api";

const TIMEZONES = ["Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura", "UTC"] as const;
const TIMEZONE_LABELS: Record<string, string> = {
  "Asia/Jakarta": "WIB - Jakarta (Asia/Jakarta)",
  "Asia/Makassar": "WITA - Makassar (Asia/Makassar)",
  "Asia/Jayapura": "WIT - Jayapura (Asia/Jayapura)",
  UTC: "UTC",
};

function urlBase64ToUint8Array(value: string): Uint8Array<ArrayBuffer> {
  const padding = "=".repeat((4 - (value.length % 4)) % 4);
  const base64 = (value + padding).replace(/-/g, "+").replace(/_/g, "/");
  const raw = window.atob(base64);
  const bytes = new Uint8Array(new ArrayBuffer(raw.length));
  for (let index = 0; index < raw.length; index++) {
    bytes[index] = raw.charCodeAt(index);
  }
  return bytes;
}

function bufferToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = "";
  for (const byte of bytes) {
    binary += String.fromCharCode(byte);
  }
  return window.btoa(binary);
}

function isIosDevice(): boolean {
  const ua = window.navigator.userAgent;
  return /iPad|iPhone|iPod/.test(ua) || (window.navigator.platform === "MacIntel" && window.navigator.maxTouchPoints > 1);
}

function isStandaloneDisplay(): boolean {
  const nav = window.navigator as Navigator & { standalone?: boolean };
  return window.matchMedia("(display-mode: standalone)").matches || nav.standalone === true;
}

function PreferencesForm({ initial }: { initial: NotificationPreferences }) {
  const queryClient = useQueryClient();
  const [dailyCloseEnabled, setDailyCloseEnabled] = useState(initial.dailyCloseEnabled);
  const [dailyCloseTime, setDailyCloseTime] = useState(initial.dailyCloseTime);
  const [billReminderEnabled, setBillReminderEnabled] = useState(initial.billReminderEnabled);
  const [billReminderDays, setBillReminderDays] = useState(String(initial.billReminderDays));
  const [weeklyRecapEnabled, setWeeklyRecapEnabled] = useState(initial.weeklyRecapEnabled);
  const [quietHoursStart, setQuietHoursStart] = useState(initial.quietHoursStart);
  const [quietHoursEnd, setQuietHoursEnd] = useState(initial.quietHoursEnd);
  const [timezone, setTimezone] = useState(initial.timezone);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [saveNotice, setSaveNotice] = useState<string | null>(null);
  const [pushBusy, setPushBusy] = useState(false);
  const [pushError, setPushError] = useState<string | null>(null);
  const [pushNotice, setPushNotice] = useState<string | null>(null);
  const [subscriptionId, setSubscriptionId] = useState<string | null>(null);
  const [deviceStatus, setDeviceStatus] = useState<"checking" | "active" | "inactive" | "unsupported">("checking");

  useEffect(() => {
    let cancelled = false;
    const detectDeviceSubscription = async () => {
      if (!("serviceWorker" in navigator) || !("PushManager" in window)) {
        if (!cancelled) {
          setDeviceStatus("unsupported");
        }
        return;
      }
      try {
        const registration = await navigator.serviceWorker.ready;
        const subscription = await registration.pushManager.getSubscription();
        if (!subscription) {
          if (!cancelled) {
            setDeviceStatus("inactive");
          }
          return;
        }
        const p256dh = subscription.getKey("p256dh");
        const auth = subscription.getKey("auth");
        if (!p256dh || !auth) {
          if (!cancelled) {
            setDeviceStatus("inactive");
          }
          return;
        }
        const saved = await subscribePush({
          endpoint: subscription.endpoint,
          keys: { p256dh: bufferToBase64(p256dh), auth: bufferToBase64(auth) },
          userAgent: navigator.userAgent,
        });
        if (!cancelled) {
          setSubscriptionId(saved.id);
          setDeviceStatus("active");
        }
      } catch {
        if (!cancelled) {
          setDeviceStatus("inactive");
        }
      }
    };
    void detectDeviceSubscription();
    return () => {
      cancelled = true;
    };
  }, []);

  const savePreferences = async () => {
    setSaving(true);
    setSaveError(null);
    setSaveNotice(null);
    const days = Number(billReminderDays);
    if (!Number.isInteger(days) || days < 1 || days > 7) {
      setSaveError("Pengingat tagihan harus bilangan bulat 1-7 hari sebelum jatuh tempo.");
      setSaving(false);
      return;
    }
    try {
      await updateNotificationPreferences({
        dailyCloseEnabled, dailyCloseTime, billReminderEnabled, billReminderDays: days,
        weeklyRecapEnabled, quietHoursStart, quietHoursEnd, timezone,
      });
      setBillReminderDays(String(days));
      setSaveNotice("Preferensi notifikasi tersimpan.");
      await queryClient.invalidateQueries({ queryKey: ["notification-preferences"] });
    } catch (error) {
      setSaveError(getErrorMessage(error));
    } finally {
      setSaving(false);
    }
  };

  const enablePush = async () => {
    setPushBusy(true);
    setPushError(null);
    setPushNotice(null);
    try {
      const ios = isIosDevice();
      if (ios && !isStandaloneDisplay()) {
        setPushError("Di iPhone/iPad, tambahkan PayManeSayMane ke Layar Utama lewat tombol Bagikan terlebih dahulu, lalu buka dari ikonnya untuk mengaktifkan notifikasi.");
        return;
      }
      if (!("serviceWorker" in navigator) || !("PushManager" in window) || !("Notification" in window)) {
        setPushError(ios ? "Notifikasi di iPhone/iPad membutuhkan versi terbaru dan aplikasi yang ditambahkan ke Layar Utama." : "Browser ini belum mendukung notifikasi.");
        return;
      }
      const permission = await Notification.requestPermission();
      if (permission !== "granted") {
        setPushError("Izin notifikasi ditolak. Izinkan lewat pengaturan situs di browser untuk mengaktifkannya.");
        return;
      }
      const publicKey = await getVapidPublicKey();
      if (!publicKey) {
        setPushError("Notifikasi belum bisa diaktifkan karena server belum siap. Coba lagi nanti.");
        return;
      }
      const registration = await navigator.serviceWorker.ready;
      let subscription = await registration.pushManager.getSubscription();
      if (!subscription) {
        subscription = await registration.pushManager.subscribe({
          userVisibleOnly: true, applicationServerKey: urlBase64ToUint8Array(publicKey),
        });
      }
      const p256dh = subscription.getKey("p256dh");
      const auth = subscription.getKey("auth");
      if (!p256dh || !auth) {
        setPushError("Gagal mendaftarkan perangkat ini untuk notifikasi. Hapus izin situs lalu aktifkan ulang.");
        return;
      }
      const saved = await subscribePush({
        endpoint: subscription.endpoint,
        keys: { p256dh: bufferToBase64(p256dh), auth: bufferToBase64(auth) },
        userAgent: navigator.userAgent,
      });
      setSubscriptionId(saved.id);
      setDeviceStatus("active");
      setPushNotice("Notifikasi aktif untuk perangkat ini.");
    } catch (error) {
      setPushError(getErrorMessage(error));
    } finally {
      setPushBusy(false);
    }
  };

  const disablePush = async () => {
    setPushBusy(true);
    setPushError(null);
    setPushNotice(null);
    try {
      if (subscriptionId) {
        await unsubscribePush(subscriptionId);
      }
      if ("serviceWorker" in navigator) {
        const registration = await navigator.serviceWorker.ready;
        const subscription = await registration.pushManager.getSubscription();
        if (subscription) {
          await subscription.unsubscribe();
        }
      }
      setSubscriptionId(null);
      setDeviceStatus("inactive");
      setPushNotice("Notifikasi dinonaktifkan untuk perangkat ini.");
    } catch (error) {
      setPushError(getErrorMessage(error));
    } finally {
      setPushBusy(false);
    }
  };

  const sendTest = async () => {
    setPushBusy(true);
    setPushError(null);
    setPushNotice(null);
    try {
      const result = await sendTestPush();
      setPushNotice(`Notifikasi uji terkirim: ${result.sent} sukses, ${result.failed} gagal.`);
    } catch (error) {
      setPushError(getErrorMessage(error));
    } finally {
      setPushBusy(false);
    }
  };

  const anyReminderEnabled = dailyCloseEnabled || billReminderEnabled || weeklyRecapEnabled;

  return (
    <Box sx={{ display: "grid", gap: 2 }}>
      {saveError ? <Alert severity="error" role="alert">{saveError}</Alert> : null}
      {saveNotice ? <Alert severity="success" role="status">{saveNotice}</Alert> : null}
      <Box sx={{ display: "grid", gap: 1 }}>
        <Typography component="h3" variant="h4" sx={{ fontSize: "1rem" }}>
          Jadwal pengingat
        </Typography>
        <FormControlLabel control={<Checkbox checked={dailyCloseEnabled} onChange={(event) => setDailyCloseEnabled(event.target.checked)} />} label="Pengingat Tutup Buku harian" />
        {dailyCloseEnabled ? (
          <TextField label="Jam pengingat Tutup Buku" type="time" value={dailyCloseTime} onChange={(event) => setDailyCloseTime(event.target.value)} sx={{ maxWidth: 240 }} />
        ) : null}
        <FormControlLabel control={<Checkbox checked={billReminderEnabled} onChange={(event) => setBillReminderEnabled(event.target.checked)} />} label="Pengingat tagihan berulang" />
        {billReminderEnabled ? (
          <TextField
            label="Ingatkan berapa hari sebelum jatuh tempo"
            type="number"
            slotProps={{ htmlInput: { min: 1, max: 7 } }}
            value={billReminderDays}
            onChange={(event) => setBillReminderDays(event.target.value)}
            helperText="1-7 hari sebelum jatuh tempo."
            sx={{ maxWidth: 300 }}
          />
        ) : null}
        <FormControlLabel control={<Checkbox checked={weeklyRecapEnabled} onChange={(event) => setWeeklyRecapEnabled(event.target.checked)} />} label="Rapor mingguan (Senin pagi)" />
      </Box>
      {anyReminderEnabled ? (
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(3, minmax(0, 1fr))" }, gap: 2 }}>
          <TextField label="Jam tenang mulai" type="time" value={quietHoursStart} onChange={(event) => setQuietHoursStart(event.target.value)} />
          <TextField label="Jam tenang selesai" type="time" value={quietHoursEnd} onChange={(event) => setQuietHoursEnd(event.target.value)} />
          <TextField
            select
            label="Zona waktu"
            value={timezone}
            onChange={(event) => setTimezone(event.target.value)}
            helperText="Dipakai untuk jadwal pengingat dan jam tenang."
          >
            {Array.from(new Set([...TIMEZONES, initial.timezone])).map((zone) => (
              <MenuItem key={zone} value={zone}>{TIMEZONE_LABELS[zone] ?? zone}</MenuItem>
            ))}
          </TextField>
        </Box>
      ) : (
        <Typography variant="body2" color="text.secondary">
          Aktifkan minimal satu pengingat untuk mengatur jam tenang dan zona waktu.
        </Typography>
      )}
      <Box>
        <NeoButton onClick={() => void savePreferences()} disabled={saving}>
          {saving ? "Menyimpan..." : "Simpan Preferensi Notifikasi"}
        </NeoButton>
      </Box>
      <Box sx={{ borderTop: "2px dashed", borderColor: "text.primary", pt: 2, display: "grid", gap: 1.5 }}>
        <Typography component="h3" variant="h4" sx={{ fontSize: "1rem" }}>
          Notifikasi perangkat ini
        </Typography>
        <Typography variant="body2" sx={{ fontWeight: 800 }}>
          Perangkat ini:{" "}
          {deviceStatus === "checking"
            ? "memeriksa status..."
            : deviceStatus === "active"
              ? "notifikasi aktif"
              : deviceStatus === "unsupported"
                ? "tidak didukung browser ini"
                : "belum aktif"}
        </Typography>
        <Typography variant="body2" color="text.secondary">
          Aktifkan notifikasi setelah menekan tombol (izin browser diminta eksplisit). Pengingat baru terkirim setelah perangkat ini aktif. Di iPhone/iPad, fitur ini hanya bekerja setelah aplikasi ditambahkan ke Layar Utama.
        </Typography>
        {pushError ? <Alert severity="error" role="alert">{pushError}</Alert> : null}
        {pushNotice ? <Alert severity="success" role="status">{pushNotice}</Alert> : null}
        <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap" }}>
          <NeoButton tone="secondary" onClick={() => void enablePush()} disabled={pushBusy}>
            {pushBusy ? "Memproses..." : "Aktifkan Notifikasi di Perangkat Ini"}
          </NeoButton>
          <NeoButton
            tone="outline"
            onClick={() => void disablePush()}
            disabled={pushBusy || deviceStatus !== "active"}
          >
            Matikan di Perangkat Ini
          </NeoButton>
          <NeoButton
            tone="outline"
            onClick={() => void sendTest()}
            disabled={pushBusy || deviceStatus !== "active"}
          >
            Kirim Notifikasi Uji
          </NeoButton>
        </Box>
      </Box>
    </Box>
  );
}

export function NotificationPreferencesCard() {
  const query = useQuery({ queryKey: ["notification-preferences"], queryFn: getNotificationPreferences });
  return (
    <NeoCard component="section" aria-labelledby="notif-heading" sx={{ p: 2.5 }}>
      <Typography id="notif-heading" component="h2" variant="h3" sx={{ fontSize: "1.25rem" }}>
        Notifikasi & pengingat
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
        Pengingat dikirim lewat notifikasi browser setelah kamu mengaktifkannya di perangkat. Jam tenang menahan semua pengingat pada rentang jam tersebut.
      </Typography>
      {query.isLoading ? (
        <Skeleton variant="rounded" height={180} />
      ) : query.isError ? (
        <Alert severity="error" role="alert" action={<NeoButton tone="outline" size="small" onClick={() => void query.refetch()}>Coba lagi</NeoButton>}>
          Gagal memuat preferensi notifikasi: {getErrorMessage(query.error)}
        </Alert>
      ) : query.data ? (
        <PreferencesForm initial={query.data} />
      ) : null}
    </NeoCard>
  );
}
