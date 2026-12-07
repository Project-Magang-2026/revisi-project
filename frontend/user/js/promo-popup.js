/* =========================================================
   POP-UP PROMO MI-MEDIA (UKURAN FLEKSIBEL + SESSION COOLDOWN 30 MENIT)
   - Langsung muncul setiap membuka tab baru di browser nyata
   - Hilang dan tidak muncul lagi saat halaman di-refresh (F5 / Ctrl+R)
   - Otomatis muncul kembali 30 menit kemudian jika masih di dalam website
   - Ukuran modal fleksibel mengikuti proporsi asli setiap foto (tanpa terpotong)
   - Tanpa loading bar & tanpa looping (tayang 1x berurutan 3 detik/gambar lalu tutup)
   - Animasi bounce lambat muncul dari tengah layar (0.95s)
   ========================================================= */
(function () {
    const isRealBrowser =
        typeof window !== "undefined" &&
        typeof document !== "undefined" &&
        typeof navigator !== "undefined" &&
        !navigator.webdriver &&
        !/HeadlessChrome|PhantomJS|bot|crawler|spider/i.test(navigator.userAgent || "");

    if (!isRealBrowser) return;

    const SESSION_KEY = "mimedia_promo_session_shown";
    const COOLDOWN_MS = 30 * 60 * 1000; // 30 menit
    const SLIDE_DURATION_MS = 3000;     // 3 detik per gambar
    const MAX_PROMO_SCAN = 10;

    let reappearTimerId = null;

    function getLastShownTimestamp() {
        try {
            const ts = Number(window.sessionStorage.getItem(SESSION_KEY));
            return Number.isFinite(ts) && ts > 0 ? ts : 0;
        } catch (e) {
            return 0;
        }
    }

    function saveLastShownTimestamp(ts = Date.now()) {
        try {
            window.sessionStorage.setItem(SESSION_KEY, String(ts));
        } catch (e) {
            // Abaikan jika sessionStorage dibatasi
        }
    }

    function getRemainingCooldownMs() {
        const lastShown = getLastShownTimestamp();
        if (!lastShown) return 0;
        const elapsed = Date.now() - lastShown;
        return elapsed >= COOLDOWN_MS ? 0 : COOLDOWN_MS - elapsed;
    }

    const isInUserFolder = /\/user(\/|$)/i.test(window.location.pathname);
    const paketPageUrl = isInUserFolder ? "paket.html" : "user/paket.html";
    const regPageUrl = isInUserFolder ? "registrasi.html" : "user/registrasi.html";

    function getSlideLink(index) {
        return index === 1 ? regPageUrl : paketPageUrl;
    }

    function probeImageUrl(url) {
        return new Promise((resolve) => {
            const img = new Image();
            img.onload = () => {
                if (img.naturalWidth > 0 && img.naturalHeight > 0) {
                    resolve(url);
                } else {
                    resolve(null);
                }
            };
            img.onerror = () => resolve(null);
            img.src = url;
        });
    }

    // Pindai otomatis folder assets/ untuk promo-1.png, promo-2.png, dst.
// Fetch poster dari Backend API
async function fetchPosterFromAPI() {
    try {
        const baseUrl = (typeof API_BASE_URL !== "undefined" 
            ? API_BASE_URL 
            : "https://revisi-project.onrender.com").replace(/\/$/, "");
        
        const response = await fetch(`${baseUrl}/api/poster`, {
            method: 'GET',
            headers: {
                'Accept': 'application/json',
            }
        });
        
        if (!response.ok) {
            console.warn(`[PromoPopup] API response: ${response.status}`);
            return [];
        }
        
        const data = await response.json();
        
        if (!data.success || !data.data) {
            return [];
        }
        
        const poster = data.data;
        
        // Cek apakah poster aktif dan punya gambar
        if (!poster.isActive || !poster.imageUrl || poster.imageUrl.trim() === '') {
            return [];
        }
        
        // Test apakah URL gambar bisa diakses
        const isAccessible = await probeImageUrl(poster.imageUrl);
        if (!isAccessible) {
            console.warn('[PromoPopup] Gambar poster tidak dapat diakses:', poster.imageUrl);
            return [];
        }
        
        return [{
            index: 1,
            image: poster.imageUrl,
            alt: poster.title || "Promo Mi-Media",
            ctaLink: getSlideLink(0)
        }];
    } catch (error) {
        console.warn('[PromoPopup] Gagal fetch dari API:', error);
        return [];
    }
}

// Pindai otomatis folder assets/ untuk promo-1.png, promo-2.png, dst. (Fallback)
async function discoverPromoAssets() {
    // 1. Coba fetch dari Backend API terlebih dahulu
    const apiPosters = await fetchPosterFromAPI();
    if (apiPosters.length > 0) {
        console.log('[PromoPopup] Poster dimuat dari Backend API');
        return apiPosters;
    }
    
    // 2. Fallback: scan file lokal di folder assets/
    console.log('[PromoPopup] Fallback: scan file lokal di folder assets/');
    const cacheBuster = Date.now();
    const candidateBases = ["/assets/", "../assets/", "./assets/"];
    const candidateExts = ["png", "jpg", "jpeg", "webp"];
    let activeBase = null;
    let activeExt = null;
    let firstImage = null;

    for (const base of candidateBases) {
        for (const ext of candidateExts) {
            const found = await probeImageUrl(`${base}promo-1.${ext}?v=${cacheBuster}`);
            if (found) {
                activeBase = base;
                activeExt = ext;
                firstImage = found;
                break;
            }
        }
        if (firstImage) break;
    }

    if (!activeBase || !activeExt || !firstImage) return [];

    const foundSlides = [
        {
            index: 1,
            image: firstImage,
            alt: "Promo Paket Internet Mi-Media 1",
            ctaLink: getSlideLink(0)
        }
    ];

    for (let i = 2; i <= MAX_PROMO_SCAN; i++) {
        const imgUrl = await probeImageUrl(`${activeBase}promo-${i}.${activeExt}?v=${cacheBuster}`);
        if (!imgUrl) break;
        foundSlides.push({
            index: i,
            image: imgUrl,
            alt: `Promo Paket Internet Mi-Media ${i}`,
            ctaLink: getSlideLink(i - 1)
        });
    }

    return foundSlides;
}

    function injectFontsAndStyles() {
        if (!document.getElementById("mimedia-promo-fonts")) {
            const fontLink = document.createElement("link");
            fontLink.id = "mimedia-promo-fonts";
            fontLink.rel = "stylesheet";
            fontLink.href = "https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@500;600;700&display=swap";
            document.head.appendChild(fontLink);
        }

        if (!document.querySelector('link[href*="remixicon"]')) {
            const riLink = document.createElement("link");
            riLink.rel = "stylesheet";
            riLink.href = "https://cdn.jsdelivr.net/npm/remixicon@4.2.0/fonts/remixicon.css";
            document.head.appendChild(riLink);
        }

        if (document.getElementById("mimedia-promo-popup-style")) return;

        const style = document.createElement("style");
        style.id = "mimedia-promo-popup-style";
        style.textContent = `
            .mm-promo-backdrop {
                position: fixed;
                inset: 0;
                z-index: 99999;
                background: rgba(15, 23, 42, 0.62);
                backdrop-filter: blur(4px);
                -webkit-backdrop-filter: blur(4px);
                display: flex;
                align-items: center;
                justify-content: center;
                padding: 16px;
                opacity: 0;
                transition: opacity 0.45s ease;
            }
            .mm-promo-backdrop.is-open {
                opacity: 1;
            }
            .mm-promo-backdrop.is-closing {
                opacity: 0;
                transition: opacity 0.28s ease;
            }

            @keyframes mmCenterBounceSlow {
                0% {
                    opacity: 0;
                    transform: scale(0.18);
                }
                42% {
                    opacity: 1;
                    transform: scale(1.07);
                }
                66% {
                    opacity: 1;
                    transform: scale(0.95);
                }
                84% {
                    opacity: 1;
                    transform: scale(1.02);
                }
                100% {
                    opacity: 1;
                    transform: scale(1);
                }
            }

            /* Modal Fleksibel Mengikuti Ukuran Asli Gambar */
            .mm-promo-modal {
                position: relative;
                width: fit-content;
                max-width: min(560px, 92vw);
                background: transparent;
                border-radius: 10px;
                overflow: hidden;
                box-shadow: 0 28px 64px rgba(2, 6, 23, 0.48);
                font-family: 'Plus Jakarta Sans', sans-serif;
                transform-origin: center center;
                transform: scale(0.18);
                opacity: 0;
            }
            .mm-promo-backdrop.is-open .mm-promo-modal {
                animation: mmCenterBounceSlow 0.95s cubic-bezier(0.22, 1, 0.36, 1) forwards;
            }
            .mm-promo-backdrop.is-closing .mm-promo-modal {
                animation: none;
                transform: scale(0.86);
                opacity: 0;
                transition: transform 0.24s ease, opacity 0.24s ease;
            }

            /* Gambar Tampil Utuh Sesuai Proporsi Aslinya */
            .mm-poster-link {
                display: block;
                line-height: 0;
                transition: opacity 0.28s ease;
            }
            .mm-poster-link.is-switching {
                opacity: 0.25;
            }
            .mm-poster-img {
                display: block;
                width: auto;
                height: auto;
                max-width: min(560px, 92vw);
                max-height: 84vh;
                max-height: 84dvh;
                object-fit: contain;
            }

            /* Tombol Close (X) Semi-Transparan */
            .mm-promo-close {
                position: absolute;
                top: 12px;
                right: 12px;
                z-index: 4;
                width: 34px;
                height: 34px;
                border: 1px solid rgba(255, 255, 255, 0.28);
                border-radius: 50%;
                background: rgba(15, 23, 42, 0.34);
                backdrop-filter: blur(6px);
                -webkit-backdrop-filter: blur(6px);
                color: rgba(255, 255, 255, 0.92);
                font-size: 1.2rem;
                display: inline-flex;
                align-items: center;
                justify-content: center;
                cursor: pointer;
                transition: background 0.22s ease, border-color 0.22s ease, transform 0.25s ease;
            }
            .mm-promo-close:hover {
                background: rgba(15, 23, 42, 0.65);
                border-color: rgba(255, 255, 255, 0.6);
                transform: rotate(90deg);
            }

            /* Kontrol Bawah Semi-Transparan */
            .mm-promo-overlay-bottom {
                position: absolute;
                left: 14px;
                right: 14px;
                bottom: 12px;
                z-index: 4;
                display: flex;
                align-items: center;
                justify-content: space-between;
                gap: 10px;
                pointer-events: none;
            }
            .mm-clean-dots,
            .mm-promo-skip {
                pointer-events: auto;
            }
            .mm-clean-dots {
                display: inline-flex;
                align-items: center;
                gap: 6px;
                padding: 6px 10px;
                border-radius: 999px;
                background: rgba(15, 23, 42, 0.34);
                backdrop-filter: blur(6px);
                -webkit-backdrop-filter: blur(6px);
            }
            .mm-clean-dot {
                width: 6px;
                height: 6px;
                border-radius: 999px;
                border: none;
                padding: 0;
                background: rgba(255, 255, 255, 0.45);
                cursor: pointer;
                transition: width 0.24s ease, background 0.24s ease;
            }
            .mm-clean-dot.active {
                width: 18px;
                background: #ffffff;
            }

            .mm-promo-skip {
                margin-left: auto;
                border: 1px solid rgba(255, 255, 255, 0.28);
                border-radius: 999px;
                background: rgba(15, 23, 42, 0.34);
                backdrop-filter: blur(6px);
                -webkit-backdrop-filter: blur(6px);
                padding: 6px 14px;
                font-family: 'Plus Jakarta Sans', sans-serif;
                font-size: 0.76rem;
                font-weight: 600;
                color: rgba(255, 255, 255, 0.92);
                cursor: pointer;
                transition: background 0.2s ease, border-color 0.2s ease;
            }
            .mm-promo-skip:hover {
                background: rgba(15, 23, 42, 0.65);
                border-color: rgba(255, 255, 255, 0.6);
                color: #ffffff;
            }
        `;
        document.head.appendChild(style);
    }

    function scheduleNextPopup(delayMs) {
        if (reappearTimerId) {
            clearTimeout(reappearTimerId);
            reappearTimerId = null;
        }
        reappearTimerId = window.setTimeout(() => {
            if (document.visibilityState === "visible") {
                initPromoPopup();
            } else {
                document.addEventListener("visibilitychange", function onTabBack() {
                    if (document.visibilityState === "visible") {
                        document.removeEventListener("visibilitychange", onTabBack);
                        initPromoPopup();
                    }
                });
            }
        }, Math.max(0, delayMs));
    }

    async function initPromoPopup() {
        if (document.getElementById("mm-promo-modal")) return;

        const remainingMs = getRemainingCooldownMs();
        if (remainingMs > 0) {
            scheduleNextPopup(remainingMs);
            return;
        }

        const promoSlides = await discoverPromoAssets();
        if (!promoSlides.length) return;

        saveLastShownTimestamp(Date.now());
        injectFontsAndStyles();

        const totalDurationMs = SLIDE_DURATION_MS * promoSlides.length;
        const firstSlide = promoSlides[0];

        let currentIndex = 0;
        let totalElapsedMs = 0;
        let lastFrameTime = null;
        let rafId = null;
        let isPaused = false;
        let isClosed = false;

        const backdrop = document.createElement("div");
        backdrop.className = "mm-promo-backdrop";
        backdrop.setAttribute("role", "dialog");
        backdrop.setAttribute("aria-modal", "true");
        backdrop.setAttribute("aria-label", "Promo Paket Internet Mi-Media");

        const dotsHtml = promoSlides.length > 1
            ? `<div class="mm-clean-dots" id="mm-clean-dots">
                   ${promoSlides.map((_, idx) => `
                       <button type="button" class="mm-clean-dot ${idx === 0 ? "active" : ""}"
                           data-slide="${idx}" aria-label="Poster ${idx + 1}"></button>
                   `).join("")}
               </div>`
            : `<div></div>`;

        backdrop.innerHTML = `
            <div class="mm-promo-modal" id="mm-promo-modal">
                <button type="button" class="mm-promo-close" id="mm-promo-close" aria-label="Tutup Promo">
                    <i class="ri-close-line"></i>
                </button>

                <a href="${firstSlide.ctaLink}" class="mm-poster-link" id="mm-poster-link">
                    <img src="${firstSlide.image}" alt="${firstSlide.alt}" class="mm-poster-img" id="mm-poster-img">
                </a>

                <div class="mm-promo-overlay-bottom">
                    ${dotsHtml}
                    <button type="button" class="mm-promo-skip" id="mm-promo-skip">Lewati</button>
                </div>
            </div>
        `;

        document.body.appendChild(backdrop);

        const modalEl = document.getElementById("mm-promo-modal");
        const linkEl = document.getElementById("mm-poster-link");
        const imgEl = document.getElementById("mm-poster-img");
        const dotsEl = document.getElementById("mm-clean-dots");

        function renderSlide(index, smooth = true) {
            const slide = promoSlides[index];
            if (!slide) return;

            const applyContent = () => {
                linkEl.href = slide.ctaLink;
                imgEl.alt = slide.alt;
                imgEl.src = slide.image;

                if (dotsEl) {
                    dotsEl.querySelectorAll(".mm-clean-dot").forEach((dot, idx) => {
                        dot.classList.toggle("active", idx === index);
                    });
                }
            };

            if (smooth) {
                linkEl.classList.add("is-switching");
                setTimeout(() => {
                    if (isClosed) return;
                    applyContent();
                    linkEl.classList.remove("is-switching");
                }, 160);
            } else {
                applyContent();
            }
        }

        function closePopup() {
            if (isClosed) return;
            isClosed = true;
            if (rafId) cancelAnimationFrame(rafId);
            document.removeEventListener("keydown", onKeyDown);

            saveLastShownTimestamp(Date.now());
            scheduleNextPopup(COOLDOWN_MS);

            backdrop.classList.remove("is-open");
            backdrop.classList.add("is-closing");
            setTimeout(() => backdrop.remove(), 260);
        }

        function tick(now) {
            if (isClosed) return;
            if (!lastFrameTime) lastFrameTime = now;
            const delta = now - lastFrameTime;
            lastFrameTime = now;

            if (!isPaused && document.visibilityState === "visible") {
                totalElapsedMs += delta;

                if (totalElapsedMs >= totalDurationMs) {
                    closePopup();
                    return;
                }

                const nextIndex = Math.min(
                    promoSlides.length - 1,
                    Math.floor(totalElapsedMs / SLIDE_DURATION_MS)
                );

                if (nextIndex !== currentIndex) {
                    currentIndex = nextIndex;
                    renderSlide(currentIndex, true);
                }
            }

            rafId = requestAnimationFrame(tick);
        }

        function onKeyDown(e) {
            if (e.key === "Escape") {
                closePopup();
            }
        }

        renderSlide(0, false);
        requestAnimationFrame(() => {
            requestAnimationFrame(() => backdrop.classList.add("is-open"));
        });
        rafId = requestAnimationFrame(tick);

        modalEl.addEventListener("mouseenter", () => { isPaused = true; });
        modalEl.addEventListener("mouseleave", () => {
            isPaused = false;
            lastFrameTime = performance.now();
        });

        if (dotsEl) {
            dotsEl.addEventListener("click", (e) => {
                const dot = e.target.closest(".mm-clean-dot");
                if (!dot) return;
                const targetIdx = Number(dot.getAttribute("data-slide"));
                if (!isNaN(targetIdx) && targetIdx !== currentIndex) {
                    currentIndex = targetIdx;
                    totalElapsedMs = targetIdx * SLIDE_DURATION_MS;
                    renderSlide(currentIndex, true);
                }
            });
        }

        document.getElementById("mm-promo-close").addEventListener("click", closePopup);
        document.getElementById("mm-promo-skip").addEventListener("click", closePopup);

        backdrop.addEventListener("click", (e) => {
            if (e.target === backdrop) closePopup();
        });

        document.addEventListener("keydown", onKeyDown);
    }

    function startWhenBrowserVisible() {
        if (document.visibilityState === "visible") {
            initPromoPopup();
        } else {
            document.addEventListener("visibilitychange", function onVisible() {
                if (document.visibilityState === "visible") {
                    document.removeEventListener("visibilitychange", onVisible);
                    initPromoPopup();
                }
            });
        }
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", startWhenBrowserVisible);
    } else {
        startWhenBrowserVisible();
    }
})();