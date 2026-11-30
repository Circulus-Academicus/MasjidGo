import { createApp } from "vue";
import App from "./App.vue";
import { router } from "./router";
import "./assets/base.css";
import "./assets/admin.css";
import "./assets/takmir.css";

createApp(App).use(router).mount("#app");
