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

    function updateLokasi(lat, lng, fetchAddress = true) {
        const latFixed = Number(lat).toFixed(6);
        const lngFixed = Number(lng).toFixed(6);
        const coordStr = `${latFixed}, ${lngFixed}`;

        inputKoordinat.value = coordStr;
        textKoordinat.innerHTML = `<i class="ri-map-pin-2-fill"></i> ${coordStr}`;
        linkGmaps.href = `https://www.google.com/maps?q=${latFixed},${lngFixed}`;

        if (fetchAddress) {
            inputAlamat.value = "Mengambil alamat lokasi...";
            fetch(`https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=${latFixed}&lon=${lngFixed}`)
                .then((res) => res.json())
                .then((data) => {
                    inputAlamat.value = data.display_name || `Koordinat: ${coordStr}`;
                })
                .catch(() => {
                    inputAlamat.value = `Koordinat: ${coordStr}`;
                });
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
        inputHp.value = inputHp.value.replace(/\D/g, "").slice(0, 12);
    });

    // 4. Submit Form ke Google Apps Script
    const form = document.getElementById("registration-form");
    const btnSubmit = document.getElementById("btn-submit");

    form.addEventListener("submit", async (e) => {
        e.preventDefault();

        const nama = document.getElementById("nama").value.trim();
        const no_hp = inputHp.value.trim();
        const paket = document.getElementById("paket").value;
        const koordinat = inputKoordinat.value.trim();
        const alamat = inputAlamat.value.trim();
        const detail_alamat = document.getElementById("detail_alamat").value.trim();

        if (no_hp.length < 10 || no_hp.length > 12) {
            alert("Nomor HP / WhatsApp harus terdiri dari 10–12 digit angka.");
            inputHp.focus();
            return;
        }

        if (!paket) {
            alert("Silakan pilih salah satu paket internet terlebih dahulu.");
            return;
        }

        btnSubmit.disabled = true;
        btnSubmit.innerHTML = `<i class="ri-loader-4-line"></i> Menyimpan Data...`;

        try {
            const response = await fetch(APPS_SCRIPT_URL, {
                method: "POST",
                headers: {
                    "Content-Type": "text/plain;charset=utf-8"
                },
                body: JSON.stringify({
                    nama,
                    no_hp,
                    paket,
                    koordinat,
                    alamat,
                    detail_alamat
                })
            });

            const result = await response.json();

            if (result.status === "success") {
                document.getElementById("display-reg-id").textContent = result.id_registrasi;
                document.getElementById("form-section").classList.add("hidden");
                document.getElementById("success-section").classList.remove("hidden");
                window.scrollTo({ top: 0, behavior: "smooth" });
            } else {
                alert("Gagal menyimpan pendaftaran: " + (result.message || "Terjadi kesalahan server."));
            }
        } catch (error) {
            console.error(error);
            alert("Koneksi ke database gagal. Pastikan deployment Apps Script berstatus 'Anyone' (Siapa saja).");
        } finally {
            btnSubmit.disabled = false;
            btnSubmit.innerHTML = `<i class="ri-send-plane-fill"></i> Kirim Pendaftaran`;
        }
    });
});