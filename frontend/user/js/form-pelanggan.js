document.addEventListener("DOMContentLoaded", () => {
    // 1. Inisialisasi Peta Satelit (Default: Serang, Banten)
    const defaultLat = -6.118500;
    const defaultLng = 106.183500;

    const map = L.map("map").setView([defaultLat, defaultLng], 16);

    // Layer Satelit Google Hybrid (Satelit + Nama Jalan)
    L.tileLayer("https://{s}.google.com/vt/lyrs=y&x={x}&y={y}&z={z}", {
        maxZoom: 20,
        subdomains: ["mt0", "mt1", "mt2", "mt3"],
        attribution: "&copy; Google Satellite"
    }).addTo(map);

    const marker = L.marker([defaultLat, defaultLng], { draggable: true }).addTo(map);

    const inputKoordinat = document.getElementById("koordinat");
    const textKoordinat = document.getElementById("koordinat-text");
    const linkGmaps = document.getElementById("link-buka-gmaps");
    const inputAlamat = document.getElementById("alamat");

    const NOMINATIM_DEBOUNCE_MS = 600;
    let nominatimTimer = null;
    let nominatimAbortController = null;

    function fetchAlamatDebounced(latFixed, lngFixed, coordStr) {
        if (nominatimTimer) {
            clearTimeout(nominatimTimer);
            nominatimTimer = null;
        }
        if (nominatimAbortController) {
            nominatimAbortController.abort();
            nominatimAbortController = null;
        }

        inputAlamat.value = "Mengambil alamat lokasi...";

        nominatimTimer = setTimeout(() => {
            nominatimTimer = null;
            const controller = new AbortController();
            nominatimAbortController = controller;

            fetch(`https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=${encodeURIComponent(latFixed)}&lon=${encodeURIComponent(lngFixed)}`, {
                signal: controller.signal,
                headers: { "Accept": "application/json" }
            })
                .then((res) => {
                    if (!res.ok) throw new Error(`HTTP ${res.status}`);
                    return res.json();
                })
                .then((data) => {
                    if (nominatimAbortController !== controller) return;
                    inputAlamat.value = data.display_name || `Koordinat: ${coordStr}`;
                })
                .catch((err) => {
                    if (err && err.name === "AbortError") return;
                    if (nominatimAbortController !== controller) return;
                    inputAlamat.value = `Koordinat: ${coordStr}`;
                });
        }, NOMINATIM_DEBOUNCE_MS);
    }

    function updateLokasi(lat, lng, fetchAddress = true) {
        const latFixed = Number(lat).toFixed(6);
        const lngFixed = Number(lng).toFixed(6);
        const coordStr = `${latFixed}, ${lngFixed}`;

        inputKoordinat.value = coordStr;
        textKoordinat.innerHTML = `<i class="ri-map-pin-2-fill"></i> ${coordStr}`;
        linkGmaps.href = `https://www.google.com/maps?q=${latFixed},${lngFixed}`;

        if (fetchAddress) {
            fetchAlamatDebounced(latFixed, lngFixed, coordStr);
        }
    }

    // Set link awal tanpa menimpa placeholder alamat sebelum user klik peta
    linkGmaps.href = `https://www.google.com/maps?q=${defaultLat},${defaultLng}`;

    marker.on("dragend", () => {
        const pos = marker.getLatLng();
        updateLokasi(pos.lat, pos.lng, true);
    });

    map.on("click", (e) => {
        marker.setLatLng(e.latlng);
        updateLokasi(e.latlng.lat, e.latlng.lng, true);
    });

    // 2. Tombol Lokasi Saya (GPS)
    const btnLokasi = document.getElementById("btn-lokasi");
    btnLokasi.addEventListener("click", () => {
        if (!navigator.geolocation) {
            alert("Browser Anda tidak mendukung fitur GPS.");
            return;
        }
        btnLokasi.innerHTML = `<i class="ri-loader-4-line"></i> Mencari GPS...`;
        btnLokasi.disabled = true;

        navigator.geolocation.getCurrentPosition(
            (pos) => {
                const { latitude, longitude } = pos.coords;
                map.setView([latitude, longitude], 18);
                marker.setLatLng([latitude, longitude]);
                updateLokasi(latitude, longitude, true);
                btnLokasi.innerHTML = `<i class="ri-crosshair-2-line"></i> Lokasi Saya (GPS)`;
                btnLokasi.disabled = false;
            },
            () => {
                alert("Gagal mengakses GPS. Pastikan izin lokasi diaktifkan atau geser pin secara manual.");
                btnLokasi.innerHTML = `<i class="ri-crosshair-2-line"></i> Lokasi Saya (GPS)`;
                btnLokasi.disabled = false;
            },
            { enableHighAccuracy: true, timeout: 10000 }
        );
    });

    // 3. Filter Input No HP Hanya Angka
    const inputHp = document.getElementById("no_hp");
    inputHp.addEventListener("input", () => {
        inputHp.value = inputHp.value.replace(/\D/g, "").slice(0, 13);
    });

    // Helper Cloudflare Turnstile
    function readTurnstileToken() {
        if (typeof window.getTurnstileToken === "function") {
            return String(window.getTurnstileToken() || "").trim();
        }
        const hiddenInput = document.getElementById("turnstile-token");
        return hiddenInput ? String(hiddenInput.value || "").trim() : "";
    }

    function setTurnstileError(msg) {
        const errEl = document.getElementById("turnstile-error");
        if (!errEl) return;
        if (msg) {
            errEl.textContent = msg;
            errEl.classList.remove("hidden");
        } else {
            errEl.classList.add("hidden");
        }
    }

    function resetTurnstileOnFailure() {
        if (typeof window.resetTurnstileWidget === "function") {
            window.resetTurnstileWidget();
        }
    }

    // 4. Submit Form ke Backend API
    const form = document.getElementById("registration-form");
    const btnSubmit = document.getElementById("btn-submit");

    form.addEventListener("submit", async (e) => {
        e.preventDefault();

        const nama = document.getElementById("nama").value.trim();
        const no_hp = inputHp.value.trim();
        const paket = document.getElementById("paket").value;
        const selectedCard = document.querySelector("#paket-cards .paket-card.selected");
        const packageId = selectedCard ? (selectedCard.getAttribute("data-id") || "").trim() : "";
        const koordinat = inputKoordinat.value.trim();
        const alamat = inputAlamat.value.trim();
        const detail_alamat = document.getElementById("detail_alamat").value.trim();

        if (!/^08\d{8,11}$/.test(no_hp)) {
            alert("Nomor HP / WhatsApp harus diawali 08 dan terdiri dari 10–13 digit angka.");
            inputHp.focus();
            return;
        }

        if (!paket) {
            alert("Silakan pilih salah satu paket internet terlebih dahulu.");
            return;
        }

        const turnstileToken = readTurnstileToken();
        if (!turnstileToken) {
            setTurnstileError("Harap selesaikan verifikasi keamanan terlebih dahulu.");
            const container = document.getElementById("cf-turnstile-container");
            if (container) container.scrollIntoView({ behavior: "smooth", block: "center" });
            return;
        }
        setTurnstileError("");

        btnSubmit.disabled = true;
        btnSubmit.innerHTML = `<i class="ri-loader-4-line"></i> Menyimpan Data...`;

        try {
            const endpoint = typeof API_REGISTER_URL !== "undefined"
                ? API_REGISTER_URL
                : `${API_BASE_URL.replace(/\/$/, "")}/api/customers/register`;

            const response = await fetch(endpoint, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "Accept": "application/json",
                    "X-Turnstile-Token": turnstileToken
                },
                body: JSON.stringify({
                    nama,
                    no_hp,
                    packageId,
                    paket,
                    koordinat,
                    alamat,
                    detail_alamat,
                    turnstileToken,
                    "cf-turnstile-response": turnstileToken
                })
            });

            const rawText = await response.text();
            let result = {};
            try {
                result = rawText ? JSON.parse(rawText) : {};
            } catch (_) {
                throw new Error(`Respons server tidak valid: ${response.status}`);
            }

            if (response.ok && result.status === "success") {
                document.getElementById("display-reg-id").textContent = result.id_registrasi;
                document.getElementById("form-section").classList.add("hidden");
                document.getElementById("success-section").classList.remove("hidden");
                window.scrollTo({ top: 0, behavior: "smooth" });
            } else {
                const errMsg = result.message || result.error || `Error ${response.status}`;
                resetTurnstileOnFailure();
                if (response.status === 403 || /captcha|turnstile|verifikasi keamanan/i.test(errMsg)) {
                    setTurnstileError(errMsg);
                }
                alert("Gagal menyimpan pendaftaran: " + errMsg);
            }
        } catch (error) {
            console.error(error);
            resetTurnstileOnFailure();
            alert("Koneksi ke server gagal. Periksa koneksi internet Anda atau pastikan domain frontend sudah diizinkan pada pengaturan CORS backend.");
        } finally {
            btnSubmit.disabled = false;
            btnSubmit.innerHTML = `<i class="ri-send-plane-fill"></i> Kirim Pendaftaran`;
        }
    });
});