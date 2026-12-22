import { createApp } from "vue";
import App from "./App.vue";
import "./style.css";

const app = createApp(App);
app.config.errorHandler = () => {
  const root = document.getElementById("app");
  if (root) root.textContent = "页面未能加载，请刷新后重试。";
};
app.mount("#app");
