console.log("✓ status.js loaded!");

document.addEventListener("DOMContentLoaded", function () {
    console.log("✓ DOM ready!");

    const form = document.getElementById("check-status-form");
    const input = document.getElementById("query-input");
    const button = document.getElementById("btn-cek");

    if (!form || !input || !button) {
        console.error("✗ Form elements tidak ditemukan!");
        return;
    }

    form.addEventListener("submit", async function (e) {
        e.preventDefault();

        const query = input.value.trim();

        if (!query) {
            showAlert("Masukkan kode registrasi atau nomor HP!", "error");
            return;
        }

        button.disabled = true;
        button.innerHTML = '<i class="ri-loader-4-line spin-icon"></i> Mencari...';
        hideAlert();
        hideResult();

        try {
            // Deteksi: No HP (08xxx) atau Kode (MMD-xxx)?
            const isPhone = /^0\d{9,12}$/.test(query);
            const baseUrl = (typeof API_BASE_URL !== "undefined"
            ? API_BASE_URL
            : "https://revisi-project.onrender.com").replace(/\/$/, "");

            const url = isPhone
                ? `${baseUrl}/api/customers/status-by-phone/${encodeURIComponent(query)}`
                : `${baseUrl}/api/customers/status/${encodeURIComponent(query)}`;

            const response = await fetch(url);
            const data = await response.json();

            if (data.status === "success") {
                displayResult(data.data);
                showResult();
            } else {
                showAlert(data.message || "Data tidak ditemukan", "error");
            }
        } catch (error) {
            console.error(error);
            showAlert("Koneksi ke server/backend gagal. Pastikan backend Go dan tunnel aktif serta dapat diakses.", "error");
        } finally {
            button.disabled = false;
            button.innerHTML = '<i class="ri-search-eye-line"></i> Cek Status';
        }
    });
});

function displayResult(data) {
  // ✅ Helper format tanggal (tetap sama)
  const formatTanggal = (dateStr) => {
    if (!dateStr) return "-";
    const date = new Date(dateStr);
    if (isNaN(date.getTime())) return dateStr;
    return date.toLocaleDateString("id-ID", {
      day: "2-digit", month: "short", year: "numeric",
      hour: "2-digit", minute: "2-digit"
    });
  };
  const formatTanggalJadwal = (dateStr) => {
    if (!dateStr) return "-";
    const date = new Date(dateStr);
    if (isNaN(date.getTime())) return dateStr;
    return date.toLocaleDateString("id-ID", {
      weekday: "long", day: "2-digit", month: "long", year: "numeric"
    });
  };

  // ✅ Mapping SESUAI output camelCase backend Go
  const resId = document.getElementById("res-id");
  if (resId) resId.textContent = data.registrationCode || "-";

  const resNama = document.getElementById("res-nama");
  if (resNama) resNama.textContent = data.fullName || "-";

  const resTanggal = document.getElementById("res-tanggal");
  if (resTanggal) resTanggal.textContent = formatTanggal(data.createdAt);

  const resPaket = document.getElementById("res-paket");
  if (resPaket) resPaket.textContent = data.selectedPackageName || "-";

  const resAlamat = document.getElementById("res-alamat");
  if (resAlamat) resAlamat.textContent = data.address || "-";

  // ✅ Link Google Maps dari latitude & longitude (bukan koordinat string)
  const mapsLink = document.getElementById("res-maps");
  if (mapsLink) {
    if (data.latitude && data.longitude) {
      mapsLink.href = `https://www.google.com/maps?q=${data.latitude},${data.longitude}`;
      mapsLink.style.display = "inline-flex";
    } else if (data.address) {
      mapsLink.href = `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(data.address)}`;
      mapsLink.style.display = "inline-flex";
    } else {
      mapsLink.style.display = "none";
    }
  }

  // ✅ Badge status (tetap sama)
  const resBadge = document.getElementById("res-badge");
  if (resBadge) {
    const statusInfo = getStatusInfo(data.status);
    resBadge.textContent = statusInfo.label;
    resBadge.style.backgroundColor = statusInfo.bg;
    resBadge.style.color = statusInfo.color;
  }

  // ✅ Section jadwal - mapping sesuai backend Go
  const scheduleSection = document.getElementById("schedule-section");
  if (scheduleSection) {
    const tglPemasangan = data.scheduledDate || "";          // ✅ dari scheduledDate
    const jamPemasangan = data.scheduledTimeSlot || "";      // ✅ dari scheduledTimeSlot
    const timTeknisi = data.assignedTechnician || "";        // ✅ dari assignedTechnician
    const catatanTeknisi = data.adminNotes || "";            // ✅ dari adminNotes

    const sudahDijadwalkan = (data.status && data.status !== "menungguJadwal");
    if (sudahDijadwalkan) {
      const elTgl = document.getElementById("res-jadwal-tanggal");
      const elJam = document.getElementById("res-jadwal-jam");
      const elTeknisi = document.getElementById("res-teknisi");
      if (elTgl) elTgl.textContent = formatTanggalJadwal(tglPemasangan) || "-";
      if (elJam) elJam.textContent = jamPemasangan || "-";
      if (elTeknisi) elTeknisi.textContent = timTeknisi || "-";

      const catatanBox = document.getElementById("res-catatan-box");
      const catatanText = document.getElementById("res-catatan-teknisi");
      if (catatanBox && catatanText) {
        if (catatanTeknisi && catatanTeknisi.trim() !== "") {
          catatanText.textContent = catatanTeknisi;
          catatanBox.classList.remove("hidden");
        } else {
          catatanBox.classList.add("hidden");
        }
      }
      scheduleSection.classList.remove("hidden");
    } else {
      scheduleSection.classList.add("hidden");
    }
  }
  updateTimeline(data.status);
}

// Helper: Get status info untuk badge
function getStatusInfo(status) {
    const statuses = {
        "menungguJadwal": {
            label: "Menunggu Jadwal",
            color: "#f59e0b",
            bg: "#fef3c7"
        },
        "dijadwalkan": {
            label: "Terjadwal",
            color: "#3b82f6",
            bg: "#dbeafe"
        },
        "progresInstalasi": {
            label: "Sedang Dipasang",
            color: "#8b5cf6",
            bg: "#ede9fe"
        },
        "menungguVerifikasi": {
            label: "Verifikasi",
            color: "#f97316",
            bg: "#ffedd5"
        },
        "selesai": {
            label: "Selesai",
            color: "#10b981",
            bg: "#d1fae5"
        }
    };
    return statuses[status] || statuses["menungguJadwal"];
}

// Helper: Update timeline step-step
function updateTimeline(status) {
    const statusOrder = [
        "menungguJadwal",
        "dijadwalkan",
        "progresInstalasi",
        "menungguVerifikasi",
        "selesai"
    ];

    const currentIndex = statusOrder.indexOf(status);
    const steps = document.querySelectorAll("#status-timeline .timeline-step");

    steps.forEach((step, index) => {
        step.classList.remove("active", "completed");
        if (index < currentIndex) {
            step.classList.add("completed");
        } else if (index === currentIndex) {
            step.classList.add("active");
        }
    });
}

// Helper functions
function showAlert(message, type = "error") {
    const alertBox = document.getElementById("status-alert");
    if (alertBox) {
        alertBox.innerHTML = `<i class="ri-error-warning-fill"></i> ${message}`;
        alertBox.classList.remove("hidden");
    }
}

function hideAlert() {
    const alertBox = document.getElementById("status-alert");
    if (alertBox) {
        alertBox.classList.add("hidden");
    }
}

function showResult() {
    const resultBox = document.getElementById("status-result");
    if (resultBox) {
        resultBox.classList.remove("hidden");
        resultBox.classList.add("reveal-anim");
        resultBox.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }
}

function hideResult() {
    const resultBox = document.getElementById("status-result");
    if (resultBox) {
        resultBox.classList.add("hidden");
        resultBox.classList.remove("reveal-anim");
    }
}