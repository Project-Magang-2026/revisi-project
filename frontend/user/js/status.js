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
      const isPhone = /^0\d{9,12}$/.test(query);
      const baseUrl = (typeof API_BASE_URL !== "undefined"
        ? API_BASE_URL
        : "https://revisi-project.onrender.com").replace(/\/$/, "");

      const url = isPhone
        ? `${baseUrl}/api/customers/status-by-phone/${encodeURIComponent(query)}`
        : `${baseUrl}/api/customers/status/${encodeURIComponent(query)}`;

      const response = await fetch(url);
      const data = await response.json();

      if (data.status === "success" && data.data) {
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

  // Data Pelanggan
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

  // Link Google Maps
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

  // Badge Status Utama
  const resBadge = document.getElementById("res-badge");
  if (resBadge) {
    const statusInfo = getStatusInfo(data.status);
    resBadge.textContent = statusInfo.label;
    resBadge.style.backgroundColor = statusInfo.bg;
    resBadge.style.color = statusInfo.color;
  }

  // Sesuaikan deskripsi Step 3 (Progres / Verifikasi SOP)
  const progresDesc = document.getElementById("res-progres-desc");
  if (progresDesc) {
    if (data.status === "menungguVerifikasi") {
      progresDesc.textContent = "Pemasangan selesai, sedang dalam tahap Verifikasi SOP oleh Koordinator Lapangan.";
    } else {
      progresDesc.textContent = "Tim teknisi lapangan sedang melakukan instalasi & pengecekan jalur.";
    }
  }

  // Section Jadwal, Teknisi & Hasil Instalasi Leader/Admin
  const scheduleSection = document.getElementById("schedule-section");
  if (scheduleSection) {
    const tglPemasangan = data.scheduledDate || "";
    const jamPemasangan = data.scheduledTimeSlot || "";
    const timTeknisi = data.assignedTechnician || "";
    const catatanTeknisi = data.adminNotes || "";

    const sudahDijadwalkan = Boolean(data.status && data.status !== "menungguJadwal");

    if (sudahDijadwalkan) {
      const elTgl = document.getElementById("res-jadwal-tanggal");
      const elJam = document.getElementById("res-jadwal-jam");
      const elTeknisi = document.getElementById("res-teknisi");

      if (elTgl) elTgl.textContent = formatTanggalJadwal(tglPemasangan) || "-";
      if (elJam) elJam.textContent = jamPemasangan || "-";
      if (elTeknisi) elTeknisi.textContent = timTeknisi || "-";

      // Tag status di header kartu jadwal
      const scheduleTag = document.getElementById("res-schedule-tag");
      if (scheduleTag) {
        if (data.status === "selesai") {
          scheduleTag.innerHTML = '<i class="ri-checkbox-circle-fill"></i> Instalasi Selesai';
        } else if (data.status === "progresInstalasi" || data.status === "menungguVerifikasi") {
          scheduleTag.innerHTML = '<i class="ri-loader-4-line"></i> Dalam Pengerjaan';
        } else {
          scheduleTag.innerHTML = '<i class="ri-checkbox-circle-fill"></i> Disetujui Admin';
        }
      }

      // Info Teknis Leader (ODP & Redaman) dan Status Bayar Admin (jika dikirim backend)
      const techMetaBox = document.getElementById("res-tech-meta");
      const odpPill = document.getElementById("res-odp-pill");
      const redamanPill = document.getElementById("res-redaman-pill");
      const bayarPill = document.getElementById("res-bayar-pill");

      const odpVal = data.odpName || data.odp || "";
      const redamanVal = data.attenuation || data.redaman || data.opticalPower || "";
      const bayarVal = data.paymentStatus || "";

      let hasTechMeta = false;

      if (odpPill && odpVal) {
        document.getElementById("res-odp").textContent = odpVal;
        odpPill.classList.remove("hidden");
        hasTechMeta = true;
      } else if (odpPill) {
        odpPill.classList.add("hidden");
      }

      if (redamanPill && redamanVal) {
        const formattedRedaman = String(redamanVal).includes("dBm") ? redamanVal : `${redamanVal} dBm`;
        document.getElementById("res-redaman").textContent = formattedRedaman;
        redamanPill.classList.remove("hidden");
        hasTechMeta = true;
      } else if (redamanPill) {
        redamanPill.classList.add("hidden");
      }

      if (bayarPill && bayarVal) {
        const normalizedBayar = String(bayarVal).trim().toLowerCase();
        const isLunas = normalizedBayar === "sudahbayar" || normalizedBayar === "lunas" || bayarVal === true;
        const labelBayar = isLunas ? "Pembayaran Lunas" : "Belum Bayar";
        document.getElementById("res-bayar").textContent = labelBayar;
        bayarPill.classList.remove("hidden");
        hasTechMeta = true;
      } else if (bayarPill) {
        bayarPill.classList.add("hidden");
      }
      if (techMetaBox) {
        techMetaBox.classList.toggle("hidden", !hasTechMeta);
      }

      // Catatan Teknis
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

// Helper: Info Badge Status
function getStatusInfo(status) {
  const statuses = {
    "menungguJadwal": {
      label: "Menunggu Jadwal",
      color: "#b45309",
      bg: "#fef3c7"
    },
    "dijadwalkan": {
      label: "Terjadwal",
      color: "#1d4ed8",
      bg: "#dbeafe"
    },
    "progresInstalasi": {
      label: "Progres Pemasangan",
      color: "#6d28d9",
      bg: "#ede9fe"
    },
    "menungguVerifikasi": {
      label: "Verifikasi SOP",
      color: "#c2410c",
      bg: "#ffedd5"
    },
    "selesai": {
      label: "Selesai",
      color: "#047857",
      bg: "#d1fae5"
    }
  };
  return statuses[status] || statuses["menungguJadwal"];
}

// Helper: Update Timeline 4 Langkah
// Helper: Update tasklist step-by-step (centang jika selesai, ikon proses jika sedang berjalan)
function updateTimeline(status) {
  const iconCheckSvg = `
      <svg class="task-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.7" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="20 6 9 17 4 12" />
      </svg>
  `;

  const iconAdminWaitSvg = `
      <svg class="task-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12a9 9 0 1 1-3-6.7L21 8" />
          <path d="M21 3v5h-5" />
          <polyline points="12 7 12 12 15 14" />
      </svg>
  `;

  const iconTechProgressSvg = `
      <svg class="task-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
          <g class="spin-arrows">
              <path d="M20.5 11A8.5 8.5 0 0 0 6.2 4.8" />
              <polyline points="6 2.5 6 5.2 8.7 5.2" />
              <path d="M3.5 13a8.5 8.5 0 0 0 14.3 6.2" />
              <polyline points="18 21.5 18 18.8 15.3 18.8" />
          </g>
          <circle cx="12" cy="12" r="2.2" />
          <path d="M12 7.8v1.1M12 15.1v1.1M7.8 12h1.1M15.1 12h1.1M9 9l.8.8M14.2 14.2l.8.8M15 9l-.8.8M9.8 14.2l-.8.8" />
      </svg>
  `;

  const defaultIcons = {
    1: iconAdminWaitSvg,
    2: '<i class="ri-calendar-check-line"></i>',
    3: iconTechProgressSvg,
    4: '<i class="ri-wifi-line"></i>'
  };

  const stepMap = {
    "menungguJadwal": 0,
    "dijadwalkan": 1,
    "progresInstalasi": 2,
    "menungguVerifikasi": 2,
    "selesai": 3
  };

  const currentIndex = stepMap[status] !== undefined ? stepMap[status] : 0;
  const isAllDone = status === "selesai";
  const steps = document.querySelectorAll("#status-timeline .timeline-step");

  // Update keterangan khusus tahap 3 jika sedang Verifikasi SOP
  const desc3 = document.getElementById("step-desc-3");
  if (desc3) {
    desc3.textContent = status === "menungguVerifikasi"
      ? "Pemasangan kabel & perangkat selesai, sedang tahap Verifikasi SOP oleh Koordinator Lapangan."
      : "Teknisi lapangan melakukan penarikan kabel & pemasangan perangkat di lokasi.";
  }

  steps.forEach((step, index) => {
    const stepNum = index + 1;
    const iconBox = document.getElementById(`step-icon-${stepNum}`);
    const pillEl = document.getElementById(`step-pill-${stepNum}`);
    const checkEl = document.getElementById(`step-check-${stepNum}`);

    step.classList.remove("active", "completed", "is-done");

    const isCompleted = isAllDone || index < currentIndex;
    const isActive = !isAllDone && index === currentIndex;

    if (isCompleted) {
      step.classList.add("completed");
      if (isAllDone && index === 3) step.classList.add("is-done");

      if (iconBox) iconBox.innerHTML = iconCheckSvg;
      if (pillEl) pillEl.textContent = "Selesai";
      if (checkEl) checkEl.innerHTML = '<i class="ri-check-line"></i>';
    } else if (isActive) {
      step.classList.add("active");

      if (iconBox) iconBox.innerHTML = defaultIcons[stepNum];
      if (checkEl) checkEl.innerHTML = ""; // Belum centang saat masih proses

      if (pillEl) {
        if (stepNum === 1) pillEl.textContent = "Menunggu Admin";
        else if (stepNum === 2) pillEl.textContent = "Terjadwal";
        else if (stepNum === 3) {
          pillEl.textContent = status === "menungguVerifikasi" ? "Verifikasi SOP" : "Sedang Proses";
        }
      }
    } else {
      if (iconBox) iconBox.innerHTML = defaultIcons[stepNum];
      if (pillEl) pillEl.textContent = "Menunggu";
      if (checkEl) checkEl.innerHTML = "";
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