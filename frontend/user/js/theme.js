(function () {
    const STORAGE_KEY = "mimedia-theme";

    function getSavedTheme() {
        try {
            const saved = localStorage.getItem(STORAGE_KEY);
            if (saved === "dark" || saved === "light") return saved;
        } catch (e) { }
        return "light";
    }

    function syncButtonState(theme) {
        const btn = document.getElementById("theme-toggle-btn");
        if (!btn) return;
        const isDark = theme === "dark";
        btn.setAttribute("aria-checked", String(isDark));
        btn.setAttribute("title", isDark ? "Night Mode Aktif" : "Day Mode Aktif");
    }

    function applyTheme(theme) {
        document.documentElement.setAttribute("data-theme", theme);
        try {
            localStorage.setItem(STORAGE_KEY, theme);
        } catch (e) { }
        syncButtonState(theme);
    }

    // Terapkan tema langsung sebelum halaman dirender (berlaku lintas semua halaman)
    applyTheme(getSavedTheme());

    document.addEventListener("DOMContentLoaded", function () {
        syncButtonState(getSavedTheme());
    });

    // Tangkap klik tombol toggle di halaman mana pun
    document.addEventListener("click", function (e) {
        const toggleBtn = e.target.closest("#theme-toggle-btn");
        if (!toggleBtn) return;

        const isCurrentlyDark = document.documentElement.getAttribute("data-theme") === "dark";
        applyTheme(isCurrentlyDark ? "light" : "dark");
    });
})();