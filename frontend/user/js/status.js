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

  function resetTurnstile() {
    if (typeof window.resetTurnstileWidget === "function") {
      window.resetTurnstileWidget();
    }
  }

  form.addEventListener("submit", async function (e) {
    e.preventDefault();

    const query = input.value.trim();

    if (!query) {
      showAlert("Masukkan kode registrasi atau nomor HP!", "error");
      return;
    }

    const turnstileToken = readTurnstileToken();
    if (!turnstileToken) {
      setTurnstileError("Harap selesaikan verifikasi keamanan terlebih dahulu.");
      showAlert("Harap selesaikan verifikasi keamanan terlebih dahulu.", "error");
      return;
    }
    setTurnstileError("");

    button.disabled = true;
    button.innerHTML = '<i class="ri-loader-4-line spin-icon"></i> Mencari...';
    hideAlert();
    hideResult();

    try {
      const normalizedPhone = normalizePhoneQuery(query);
      const baseUrl = (typeof API_BASE_URL !== "undefined"
        ? API_BASE_URL
        : "https://revisi-project.onrender.com").replace(/\/$/, "");

      const url = normalizedPhone
        ? `${baseUrl}/api/customers/status-by-phone/${encodeURIComponent(normalizedPhone)}`
        : `${baseUrl}/api/customers/status/${encodeURIComponent(query.toUpperCase())}`;

      const response = await fetch(url, {
        method: "GET",
        headers: {
          "Accept": "application/json",
          "X-Turnstile-Token": turnstileToken
        }
      });

      const rawText = await response.text();
      let data = {};
      try {
        data = rawText ? JSON.parse(rawText) : {};
      } catch (_) {
        throw new Error(`Respons server tidak valid (${response.status})`);
      }

      if (response.ok && data.status === "success" && data.data) {
        displayResult(data.data);
        showResult();
        // Token Turnstile bersifat sekali pakai; reset agar pencarian berikutnya dapat langsung digunakan
        resetTurnstile();
      } else {
        const errMsg = data.message || data.error || "Data tidak ditemukan";
        resetTurnstile();
        if (response.status === 403 || /captcha|turnstile|verifikasi keamanan/i.test(errMsg)) {
          setTurnstileError(errMsg);
        }
        showAlert(errMsg, "error");
      }
    } catch (error) {
      console.error(error);
      resetTurnstile();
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
  const resNama = document.getElementById("res-nama");
  if (resNama) resNama.textContent = sanitizeDisplayText(data.fullName);

  const resTanggal = document.getElementById("res-tanggal");
  if (resTanggal) resTanggal.textContent = formatTanggal(data.createdAt);

  const resPaket = document.getElementById("res-paket");
  if (resPaket) resPaket.textContent = sanitizeDisplayText(data.selectedPackageName || data.selectedPackage);

  const resAlamat = document.getElementById("res-alamat");
  if (resAlamat) resAlamat.textContent = sanitizeDisplayText(data.address);

  // Link Google Maps (validasi koordinat numerik & encoding aman)
  const mapsLink = document.getElementById("res-maps");
  if (mapsLink) {
    mapsLink.rel = "noopener noreferrer";
    const lat = Number(data.latitude);
    const lng = Number(data.longitude);
    const hasValidCoords =
      data.latitude !== null &&
      data.latitude !== undefined &&
      data.latitude !== "" &&
      data.longitude !== null &&
      data.longitude !== undefined &&
      data.longitude !== "" &&
      Number.isFinite(lat) &&
      Number.isFinite(lng) &&
      (lat !== 0 || lng !== 0) &&
      lat >= -90 && lat <= 90 &&
      lng >= -180 && lng <= 180;

    if (hasValidCoords) {
      mapsLink.href = `https://www.google.com/maps?q=${encodeURIComponent(`${lat},${lng}`)}`;
      mapsLink.style.display = "inline-flex";
    } else if (data.address && String(data.address).trim() !== "") {
      mapsLink.href = `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(String(data.address).trim())}`;
      mapsLink.style.display = "inline-flex";
    } else {
      mapsLink.removeAttribute("href");
      mapsLink.style.display = "none";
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

      const odpVal = data.odpPortUsed || data.odpName || data.odp || "";
      const rawAttenuation =
        (typeof data.opticalAttenuationDbm === "number" && Number.isFinite(data.opticalAttenuationDbm) && data.opticalAttenuationDbm !== 0)
          ? data.opticalAttenuationDbm
          : (data.attenuation || data.redaman || data.opticalPower || "");
      const bayarVal = data.paymentStatus || "";

      let hasTechMeta = false;

      const elOdp = document.getElementById("res-odp");
      if (odpPill && elOdp && String(odpVal).trim() !== "") {
        elOdp.textContent = String(odpVal).trim();
        odpPill.classList.remove("hidden");
        hasTechMeta = true;
      } else if (odpPill) {
        odpPill.classList.add("hidden");
      }

      const elRedaman = document.getElementById("res-redaman");
      if (redamanPill && elRedaman && String(rawAttenuation).trim() !== "") {
        const redamanStr = String(rawAttenuation).trim();
        const formattedRedaman = redamanStr.toLowerCase().includes("dbm") ? redamanStr : `${redamanStr} dBm`;
        elRedaman.textContent = formattedRedaman;
        redamanPill.classList.remove("hidden");
        hasTechMeta = true;
      } else if (redamanPill) {
        redamanPill.classList.add("hidden");
      }

      const elBayar = document.getElementById("res-bayar");
      if (bayarPill && elBayar && bayarVal) {
        const normalizedBayar = String(bayarVal).trim().toLowerCase();
        const isLunas = normalizedBayar === "sudahbayar" || normalizedBayar === "lunas" || bayarVal === true;
        const labelBayar = isLunas ? "Pembayaran Lunas" : "Belum Bayar";
        elBayar.textContent = labelBayar;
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

// Normalisasi input nomor HP Indonesia (+62 / 62 / 08 / 8 dengan spasi, strip, titik, atau kurung) ke format 08xxx
function normalizePhoneQuery(raw) {
  const trimmed = String(raw || "").trim();
  if (!trimmed || /[a-zA-Z]/.test(trimmed)) return null;

  let digits = trimmed.replace(/\D/g, "");
  if (digits.startsWith("628")) {
    digits = "0" + digits.slice(2);
  } else if (digits.startsWith("8") && digits.length >= 9 && digits.length <= 12) {
    digits = "0" + digits;
  }

  return /^08\d{8,11}$/.test(digits) ? digits : null;
}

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

// Helper sanitasi teks untuk mencegah injeksi HTML/XSS
function escapeHtml(value) {
  return String(value ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function sanitizeDisplayText(value, fallback = "-") {
  const cleaned = String(value ?? "").replace(/[\u0000-\u001F\u007F]/g, "").trim();
  return cleaned || fallback;
}

// Helper functions
function showAlert(message, type = "error") {
  const alertBox = document.getElementById("status-alert");
  if (!alertBox) return;

  const safeMessage = sanitizeDisplayText(message, "Terjadi kesalahan.");
  const icon = document.createElement("i");
  icon.className = type === "success" ? "ri-checkbox-circle-fill" : "ri-error-warning-fill";

  const textNode = document.createTextNode(` ${safeMessage}`);
  alertBox.replaceChildren(icon, textNode);
  alertBox.classList.remove("hidden");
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