<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import AdminShell from "../gallery/AdminShell.vue";
import TkShell from "../gallery/TkShell.vue";
import ModalDialog from "../components/ModalDialog.vue";
import UiButton from "../components/UiButton.vue";
import UiField from "../components/UiField.vue";
import UiInput from "../components/UiInput.vue";
import LoginView from "./LoginView.vue";
import DashboardView from "./DashboardView.vue";
import KycListView from "./KycListView.vue";
import KycDetailView from "./KycDetailView.vue";
import ModerationView from "./ModerationView.vue";
import MosquesView from "./MosquesView.vue";
import WebhookView from "./WebhookView.vue";
import TkSummary from "../tk/TkSummary.vue";
import TkKyc from "../tk/TkKyc.vue";
import TkKajian from "../tk/TkKajian.vue";
import TkJumat from "../tk/TkJumat.vue";
import TkScan from "../tk/TkScan.vue";
import TkCash from "../tk/TkCash.vue";
import TkStaff from "../tk/TkStaff.vue";
import TkCommittee from "../tk/TkCommittee.vue";
import TkDonation from "../tk/TkDonation.vue";
import TkSettings from "../tk/TkSettings.vue";
import TkMore from "../tk/TkMore.vue";
import TkBtn from "../tk/TkBtn.vue";
import TkIcon from "../tk/TkIcon.vue";

const route = useRoute();
const portal = computed(() => (route.query.portal === "takmir" ? "takmir" : "admin"));
const adminFrames = [
  { label: "Admin / Dashboard", comp: DashboardView, active: "/admin/dashboard" },
  { label: "Admin / Verifikasi KYC (daftar)", comp: KycListView, active: "/admin/kyc" },
  { label: "Admin / Verifikasi KYC (detail)", comp: KycDetailView, active: "/admin/kyc" },
  { label: "Admin / Moderasi", comp: ModerationView, active: "/admin/moderasi" },
  { label: "Admin / Masjid", comp: MosquesView, active: "/admin/masjid" },
  { label: "Admin / Webhook", comp: WebhookView, active: "/admin/webhook" },
];
const tkFrames = [
  { label: "Takmir / Ringkasan", comp: TkSummary, current: "Ringkasan" },
  { label: "Takmir / Daftar Masjid & KYC", comp: TkKyc, current: "Ringkasan" },
  { label: "Takmir / Kajian", comp: TkKajian, current: "Kajian" },
  { label: "Takmir / Jumat Berkah", comp: TkJumat, current: "Jumat Berkah" },
  { label: "Takmir / Scan", comp: TkScan, current: "Scan", scan: true },
  { label: "Takmir / Kas & Laporan", comp: TkCash, current: "Kas & Laporan" },
  { label: "Takmir / Petugas", comp: TkStaff, current: "Petugas" },
  { label: "Takmir / Panitia", comp: TkCommittee, current: "Panitia" },
  { label: "Takmir / Donasi", comp: TkDonation, current: "Donasi" },
  { label: "Takmir / Pengaturan", comp: TkSettings, current: "Pengaturan" },
  { label: "Takmir / Lainnya", comp: TkMore, current: "Lainnya" },
];
</script>
<template>
  <div class="g-wrap">
    <template v-if="portal === 'admin'">
      <div class="g-item"><div class="g-label">Admin / Login</div><div class="g-frame g-login" style="width: 1440px"><LoginView /></div></div>
      <div v-for="f in adminFrames" :key="f.label" class="g-item">
        <div class="g-label">{{ f.label }}</div>
        <div class="g-frame" style="width: 1440px"><AdminShell :active="f.active"><component :is="f.comp" /></AdminShell></div>
      </div>
      <div class="g-item"><div class="g-label">Admin / Dialog Tolak Pengajuan KYC</div>
        <div class="g-frame g-dialog adm" style="width: 1440px">
          <ModalDialog open title="Tolak Pengajuan" description="Takmir akan menerima hasil evaluasi melalui notifikasi in-app dan email." danger>
            <UiField label="Alasan penolakan (wajib)"><textarea class="input textarea" placeholder="Jelaskan data yang perlu diperbaiki..." /></UiField>
            <template #footer><UiButton variant="secondary">Batal</UiButton><UiButton variant="danger" disabled>Tolak Pengajuan</UiButton></template>
          </ModalDialog>
        </div></div>
      <div class="g-item"><div class="g-label">Admin / Dialog Replay Webhook</div>
        <div class="g-frame g-dialog adm" style="width: 1440px">
          <ModalDialog open title="Jalankan Replay Idempoten?" description="Webhook gagal akan diproses ulang dengan kunci idempotensi yang sama." danger>
            <template #footer><UiButton variant="secondary">Batal</UiButton><UiButton variant="danger">Jalankan Replay Idempoten</UiButton></template>
          </ModalDialog>
        </div></div>
      <div class="g-item"><div class="g-label">Admin / Dialog Bekukan Masjid</div>
        <div class="g-frame g-dialog adm" style="width: 1440px">
          <ModalDialog open title="Bekukan Akun Masjid (Suspend)" description="Masjid yang dibekukan tidak akan muncul di aplikasi Jamaah dan donasi QRIS dinonaktifkan sementara." danger>
            <UiField label="Ketik nama masjid untuk mengonfirmasi pembekuan"><UiInput placeholder="Ketik nama masjid persis" /></UiField>
            <template #footer><UiButton variant="secondary">Batal</UiButton><UiButton variant="danger" disabled>Konfirmasi Pembekuan</UiButton></template>
          </ModalDialog>
        </div></div>
    </template>
    <template v-else>
      <div v-for="f in tkFrames" :key="f.label" class="g-item g-tk">
        <div class="g-label">{{ f.label }}</div>
        <div class="g-frame"><TkShell :current="f.current" :scan="f.scan"><component :is="f.comp" /></TkShell></div>
      </div>
      <div class="g-item g-tk"><div class="g-label">Takmir / Dialog Koreksi</div>
        <div class="g-frame g-dialog tk">
          <div class="modal-backdrop"><div class="dialog">
            <div class="dialog-icon"><TkIcon name="alert" /></div><h2>Koreksi transaksi ini?</h2>
            <p>Entri asal tidak akan dihapus. Sistem membuat entri pembalik berlabel “Koreksi” agar jejak kas tetap utuh.</p>
            <label>Catatan koreksi (wajib)<textarea placeholder="Contoh: Nominal pada nota tidak sesuai" /></label>
            <div class="button-row"><TkBtn variant="outline">Batal</TkBtn><TkBtn variant="danger" disabled>Buat koreksi</TkBtn></div>
          </div></div>
        </div></div>
    </template>
  </div>
</template>
<style>
.g-wrap { padding: 32px; background: #e4e1d9; min-height: 100vh; }
.g-item { margin: 0 auto 56px; width: max-content; max-width: 100%; }
.g-item.g-tk { width: 100%; }
.g-label { font: 700 14px "Plus Jakarta Sans", sans-serif; margin-bottom: 10px; color: #1b2a24; }
.g-frame { position: relative; transform: translate(0, 0); overflow: hidden; background: #f7f3ea; border: 1px solid #cfd4cf; }
.g-login .adm .login-page { height: 900px; min-height: 0; }
.g-dialog { height: 640px; }
.g-dialog.tk { height: 640px; }
.g-frame .scanner { height: 820px; }
.g-frame .tk .app { min-height: 0; }
.g-frame .tk .scan-page .scanner { height: 820px; }
</style>
