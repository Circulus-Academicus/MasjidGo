import { createRouter, createWebHashHistory } from "vue-router";
import { ui } from "./store";

const home = () => (ui.role === "admin" ? "/admin/dashboard" : "/takmir/ringkasan");

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/login", name: "login", component: () => import("./views/LoginView.vue") },
    {
      path: "/admin",
      component: () => import("./components/AdminLayout.vue"),
      meta: { role: "admin" },
      redirect: "/admin/dashboard",
      children: [
        { path: "dashboard", component: () => import("./views/DashboardView.vue") },
        { path: "kyc", component: () => import("./views/KycListView.vue") },
        { path: "kyc/:id", component: () => import("./views/KycDetailView.vue") },
        { path: "moderasi", component: () => import("./views/ModerationView.vue") },
        { path: "masjid", component: () => import("./views/MosquesView.vue") },
        { path: "webhook", component: () => import("./views/WebhookView.vue") },
      ],
    },
    {
      path: "/takmir",
      component: () => import("./tk/TakmirLayout.vue"),
      meta: { role: "takmir" },
      redirect: "/takmir/ringkasan",
      children: [
        { path: "ringkasan", component: () => import("./tk/TkSummary.vue") },
        { path: "kyc", component: () => import("./tk/TkKyc.vue") },
        { path: "kajian", component: () => import("./tk/TkKajian.vue") },
        { path: "jumat-berkah", component: () => import("./tk/TkJumat.vue") },
        { path: "scan", component: () => import("./tk/TkScan.vue") },
        { path: "kas", component: () => import("./tk/TkCash.vue") },
        { path: "petugas", component: () => import("./tk/TkStaff.vue") },
        { path: "panitia", component: () => import("./tk/TkCommittee.vue") },
        { path: "donasi", component: () => import("./tk/TkDonation.vue") },
        { path: "pengaturan", component: () => import("./tk/TkSettings.vue") },
        { path: "lainnya", component: () => import("./tk/TkMore.vue") },
      ],
    },
    // Galeri semua layar untuk diimpor ke Figma (html.to.design). ?portal=admin | takmir
    { path: "/galeri", name: "gallery", component: () => import("./views/GalleryView.vue") },
    { path: "/:pathMatch(.*)*", redirect: "/login" },
  ],
});

// Penjaga rute hanya untuk kenyamanan UI. Hak akses sebenarnya wajib dicek di server (JWT + mosque_members).
router.beforeEach((to) => {
  if (to.name === "gallery") return true;
  if (!ui.loggedIn) return to.name === "login" ? true : { name: "login" };
  if (to.name === "login") return home();
  const need = to.matched.find((r) => r.meta.role)?.meta.role;
  if (need && need !== ui.role) return home();
});

router.afterEach(() => {
  ui.viewState = "data";
  ui.drawer = null;
  ui.dialog = null;
  window.scrollTo({ top: 0 });
});
