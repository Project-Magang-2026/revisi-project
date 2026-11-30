document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("check-status-form");
    const queryInput = document.getElementById("query-input");
    const btnCek = document.getElementById("btn-cek");
    const alertBox = document.getElementById("status-alert");
    const resultBox = document.getElementById("status-result");

    const stepMap = {
        "tidak dijadwalkan": 1,
        "menunggu jadwal": 1,
        "terjadwal": 2,
        "dijadwalkan": 2
    };

    function formatTanggal(rawDate) {
        if (!rawDate) return "-";
        const str = String(rawDate).trim();
        if (str === "" || str === "-") return "-";

        if (/^\d{1,2}\/\d{1,2}\/\d{4}/.test(str)) {
            return str;
        }

        const parsed = new Date(str);
        if (!isNaN(parsed.getTime())) {
            const tgl = parsed.toLocaleDateString("id-ID", {
                day: "2-digit",
                month: "short",
                year: "numeric"
            });
            const jam = parsed.toLocaleTimeString("id-ID", {
                hour: "2-digit",
                minute: "2-digit",
                hour12: false
            }).replace(".", ":");
            return `${tgl}, ${jam} WIB`;
        }

        return str;
    }

    function renderTimeline(statusText) {
        const normalized = (statusText || "Tidak Dijadwalkan").toLowerCase().trim();
        const currentStep = stepMap[normalized] || 1;
        const steps = document.querySelectorAll("#status-timeline .timeline-step");

        steps.forEach((el) => {
            const stepNum = Number(el.getAttribute("data-step"));
            el.classList.remove("active", "completed");

            if (stepNum < currentStep) {
                el.classList.add("completed");
            } else if (stepNum === currentStep) {
                el.classList.add(currentStep === 2 ? "completed" : "active");
            }
        });

        const badge = document.getElementById("res-badge");
        badge.textContent = currentStep === 2 ? "Terjadwal" : "Tidak Dijadwalkan";
        if (currentStep === 2) {
            badge.classList.add("done");
        } else {
            badge.classList.remove("done");
        }
    }

    form.addEventListener("submit", async (e) => {
        e.preventDefault();
        const q = queryInput.value.trim();
        if (!q) return;

        alertBox.classList.add("hidden");
        resultBox.classList.add("hidden");
        resultBox.classList.remove("reveal-anim");
        btnCek.disabled = true;
        btnCek.innerHTML = `<i class="ri-loader-4-line spin-icon"></i> Mencari Data...`;

        try {
            const url = `${APPS_SCRIPT_URL}?q=${encodeURIComponent(q)}`;
            const response = await fetch(url);
            const res = await response.json();

            if (res.status === "success" && res.data) {
                const d = res.data;

                document.getElementById("res-id").textContent = d.id_registrasi || "-";
                document.getElementById("res-nama").textContent = d.nama || "-";
                document.getElementById("res-tanggal").textContent = formatTanggal(d.tanggal || d.tanggal_daftar);
                document.getElementById("res-paket").textContent = d.paket || "-";

                const alamatLengkap = [d.alamat, d.detail_alamat].filter(Boolean).join(" — ");
                document.getElementById("res-alamat").textContent = alamatLengkap || "-";

                const mapsLink = document.getElementById("res-maps");
                if (d.link_maps) {
                    mapsLink.href = d.link_maps;
                    mapsLink.style.display = "inline-flex";
                } else if (d.koordinat) {
                    const cleanCoord = String(d.koordinat).replace(/\s+/g, "");
                    mapsLink.href = `https://www.google.com/maps?q=${cleanCoord}`;
                    mapsLink.style.display = "inline-flex";
                } else {
                    mapsLink.style.display = "none";
                }

                renderTimeline(d.status_instalasi || d.status_pemasangan);
                resultBox.classList.remove("hidden");

                requestAnimationFrame(() => {
                    resultBox.classList.add("reveal-anim");
                    resultBox.scrollIntoView({ behavior: "smooth", block: "nearest" });
                });
            } else {
                alertBox.innerHTML = `<i class="ri-error-warning-fill"></i> ${res.message || "Data pendaftaran tidak ditemukan."}`;
                alertBox.classList.remove("hidden");
            }
        } catch (error) {
            console.error(error);
            alertBox.innerHTML = `<i class="ri-wifi-off-line"></i> Gagal terhubung ke server database. Coba beberapa saat lagi.`;
            alertBox.classList.remove("hidden");
        } finally {
            btnCek.disabled = false;
            btnCek.innerHTML = `<i class="ri-search-eye-line"></i> Cek Status`;
        }
    });
});