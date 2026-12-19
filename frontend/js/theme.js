// The illustration palette supports both light and dark modes.
(() => {
  const root = document.documentElement;
  let theme = "light";
  try {
    const saved = localStorage.getItem("mahin-portfolio-theme");
    if (saved === "light" || saved === "dark") theme = saved;
  } catch { /* Storage may be restricted; use the default light palette. */ }
  root.dataset.theme = theme;

  function sync() {
    const button = document.getElementById("theme-toggle");
    if (!button) return;
    const dark = root.dataset.theme === "dark";
    button.textContent = dark ? "☀" : "☾";
    button.setAttribute("aria-label", dark ? "Switch to light theme" : "Switch to dark theme");
    button.setAttribute("aria-pressed", String(dark));
    button.title = dark ? "Light theme" : "Dark theme";
    document.querySelector('meta[name="theme-color"]').setAttribute("content", dark ? "#191421" : "#fcfafc");
  }

  document.addEventListener("DOMContentLoaded", () => {
    sync();
    const button = document.getElementById("theme-toggle");
    button.addEventListener("click", () => {
      root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
      try { localStorage.setItem("mahin-portfolio-theme", root.dataset.theme); } catch { /* Optional persistence. */ }
      sync();
    });
  });
})();
