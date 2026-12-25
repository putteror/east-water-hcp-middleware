let allPeople = [];
let plateTags = [];
let currentPage = 1;
let totalPages = 1;
let pageSize = 10;
let alCurrentPage = 1;
let alTotalPages = 1;
let alPageSize = 10;
let activePage = 'list';
const API_KEY_STORAGE = 'eastwater_api_key';

function getApiKey() {
  try {
    return localStorage.getItem(API_KEY_STORAGE) || '';
  } catch (e) {
    return '';
  }
}

function updateApiKeyBadge() {
  const btn = document.getElementById('apiKeyBtn');
  const icon = document.getElementById('apiKeyIcon');
  const text = document.getElementById('apiKeyBtnText');
  if (!btn || !icon) return;
  if (getApiKey()) {
    btn.className = 'px-3 py-2 rounded-xl text-xs font-medium bg-emerald-50/90 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-400 hover:bg-emerald-100/80 transition flex items-center space-x-1.5';
    icon.className = 'fa-solid fa-key text-xs text-emerald-600 dark:text-emerald-400';
    if (text) text.innerText = 'API Key ✓';
  } else {
    btn.className = 'px-3 py-2 rounded-xl text-xs font-medium bg-white/60 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:text-blue-600 transition flex items-center space-x-1.5';
    icon.className = 'fa-solid fa-key text-xs';
    if (text) text.innerText = 'API Key';
  }
}

function openApiKeyModal(errorMsg = '') {
  const modal = document.getElementById('apiKeyModal');
  const input = document.getElementById('apiKeyInput');
  const errBox = document.getElementById('apiKeyError');
  if (!modal || !input) return;
  input.value = getApiKey();
  input.type = 'password';
  const eye = document.getElementById('apiKeyEyeIcon');
  if (eye) eye.className = 'fa-solid fa-eye text-xs';
  if (errBox) {
    if (errorMsg) {
      errBox.innerText = errorMsg;
      errBox.classList.remove('hidden');
    } else {
      errBox.classList.add('hidden');
    }
  }
  modal.classList.remove('hidden');
  setTimeout(() => input.focus(), 50);
}

function closeApiKeyModal() {
  const modal = document.getElementById('apiKeyModal');
  if (modal) modal.classList.add('hidden');
}

function toggleApiKeyVisibility() {
  const input = document.getElementById('apiKeyInput');
  const eye = document.getElementById('apiKeyEyeIcon');
  if (!input || !eye) return;
  if (input.type === 'password') {
    input.type = 'text';
    eye.className = 'fa-solid fa-eye-slash text-xs';
  } else {
    input.type = 'password';
    eye.className = 'fa-solid fa-eye text-xs';
  }
}

function reloadCurrentPageData() {
  loadPeopleList();
  if (activePage === 'access-levels') {
    loadAccessLevels();
  } else if (activePage === 'settings') {
    loadSettings();
  }
}

function saveApiKey(e) {
  if (e) e.preventDefault();
  const input = document.getElementById('apiKeyInput');
  const val = input ? input.value.trim() : '';
  try {
    if (val) {
      localStorage.setItem(API_KEY_STORAGE, val);
    } else {
      localStorage.removeItem(API_KEY_STORAGE);
    }
  } catch (err) {}
  updateApiKeyBadge();
  closeApiKeyModal();
  reloadCurrentPageData();
}

function clearApiKey() {
  try {
    localStorage.removeItem(API_KEY_STORAGE);
  } catch (err) {}
  const input = document.getElementById('apiKeyInput');
  if (input) input.value = '';
  updateApiKeyBadge();
  closeApiKeyModal();
}

async function apiFetch(url, opts = {}) {
  const headers = Object.assign({}, opts.headers || {});
  const apiKey = getApiKey();
  if (apiKey) {
    headers['x-api-key'] = apiKey;
  }
  const res = await fetch(url, Object.assign({}, opts, { headers }));
  if (res.status === 401) {
    openApiKeyModal(apiKey ? 'API Key ไม่ถูกต้อง กรุณากรอกใหม่อีกครั้ง' : 'เซิร์ฟเวอร์นี้เปิดใช้งาน API Key กรุณากรอก x-api-key เพื่อใช้งานหน้า UI');
  }
  return res;
}

window.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') closeApiKeyModal();
});

window.addEventListener('DOMContentLoaded', () => {
  updateApiKeyBadge();
  checkHealth();
  loadPeopleList();
  setDefaultDates();
});

// Light / Dark Theme Toggle
function toggleTheme() {
  const root = document.documentElement;
  const icon = document.getElementById('themeIcon');
  root.classList.toggle('dark');
  if (root.classList.contains('dark')) {
    icon.className = 'fa-solid fa-sun text-xs text-amber-400';
  } else {
    icon.className = 'fa-solid fa-moon text-xs';
  }
}

// Page Navigation (Left Liquid Glass Sidebar)
function switchPage(pageName) {
  activePage = pageName;
  ['list', 'upsert', 'access-levels', 'settings'].forEach(p => {
    const section = document.getElementById(`page-${p}`);
    const btn = document.getElementById(`navBtn-${p}`);
    if (!section || !btn) return;
    if (p === pageName) {
      section.classList.remove('hidden');
      btn.className = 'w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-semibold transition bg-blue-600 text-white shadow-md shadow-blue-600/25';
    } else {
      section.classList.add('hidden');
      btn.className = 'w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-medium transition text-slate-600 dark:text-slate-300 hover:bg-white/60 dark:hover:bg-slate-800/50';
    }
  });
  if (pageName === 'access-levels') {
    loadAccessLevels();
  } else if (pageName === 'settings') {
    loadSettings();
  }
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

function openUpsertPageNew() {
  resetForm();
  document.getElementById('upsertPageTitle').innerText = 'เพิ่มข้อมูลบุคคล (Check-In)';
  document.getElementById('upsertDeleteBtn').classList.add('hidden');
  switchPage('upsert');
}

// Sync Sidebar Preview (no-op if unified form layout is used)
function syncSidebarPreview() {}

// Plate Tags
function handlePlateKeydown(e) {
  if (e.key === 'Enter') {
    e.preventDefault();
    const input = document.getElementById('plateTagInput');
    const val = input.value.trim();
    if (val) {
      val.split(',').map(s => s.trim()).filter(Boolean).forEach(p => {
        if (!plateTags.includes(p)) plateTags.push(p);
      });
      input.value = '';
      renderPlateTags();
    }
  }
}

function removePlateTag(index) {
  plateTags.splice(index, 1);
  renderPlateTags();
}

function renderPlateTags() {
  const container = document.getElementById('plateTagsContainer');
  container.innerHTML = plateTags.map((plate, i) => `
    <span class="inline-flex items-center space-x-1.5 px-3 py-1 rounded-full text-xs font-medium bg-blue-50 dark:bg-blue-950/60 text-blue-700 dark:text-sky-300 border border-blue-200 dark:border-blue-800">
      <i class="fa-solid fa-car-side text-[10px]"></i>
      <span>${plate}</span>
      <button type="button" onclick="removePlateTag(${i})" class="text-blue-400 hover:text-rose-500 ml-1">
        <i class="fa-solid fa-xmark text-[10px]"></i>
      </button>
    </span>
  `).join('');
  syncSidebarPreview();
}

async function checkHealth() {
  const badge = document.getElementById('healthBadge');
  const text = document.getElementById('healthText');
  try {
    const res = await fetch('/health');
    const json = await res.json();
    if (json.data && json.data.hikcentral === 'connected') {
      badge.className = 'flex items-center space-x-2 px-3.5 py-1.5 rounded-full text-xs font-medium bg-emerald-50/90 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800';
      text.innerHTML = '<span class="w-2 h-2 rounded-full bg-emerald-500 inline-block mr-1"></span> HikCentral: Connected';
    } else {
      badge.className = 'flex items-center space-x-2 px-3.5 py-1.5 rounded-full text-xs font-medium bg-amber-50/90 dark:bg-amber-950/60 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-800';
      text.innerHTML = '<span class="w-2 h-2 rounded-full bg-amber-500 inline-block mr-1"></span> HikCentral: Unreachable / Mock';
    }
  } catch (e) {
    badge.className = 'flex items-center space-x-2 px-3.5 py-1.5 rounded-full text-xs font-medium bg-rose-50/90 dark:bg-rose-950/60 text-rose-700 dark:text-rose-400 border border-rose-200 dark:border-rose-800';
    text.innerHTML = '<span class="w-2 h-2 rounded-full bg-rose-500 inline-block mr-1"></span> Gateway Offline';
  }
}

function setDefaultDates() {
  const now = new Date(Date.now() + 5 * 60 * 1000);
  const endOfToday = new Date(now.getTime());
  endOfToday.setHours(23, 59, 0, 0);

  const toISOStr = (d) => {
    const pad = n => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
  };

  document.getElementById('startDateTime').value = toISOStr(now);
  document.getElementById('endDateTime').value = toISOStr(endOfToday);
}

function appendDoor(name) {
  const input = document.getElementById('deviceNames');
  const current = input.value.trim();
  if (!current) {
    input.value = name;
  } else {
    const parts = current.split(',').map(s => s.trim());
    if (!parts.includes(name)) {
      parts.push(name);
      input.value = parts.join(', ');
    }
  }
  syncSidebarPreview();
}

function handleImageUpload(e) {
  const file = e.target.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = function(event) {
    setPreviewImage(event.target.result);
  };
  reader.readAsDataURL(file);
}

function setPreviewImage(base64) {
  document.getElementById('faceImageBase64').value = base64;

  const sideImg = document.getElementById('sidebarAvatarPreview');
  if (sideImg) {
    sideImg.src = base64;
    sideImg.classList.remove('hidden');
  }
  const sidePh = document.getElementById('sidebarPlaceholder');
  if (sidePh) sidePh.classList.add('hidden');

  const cardImg = document.getElementById('cardFacePreview');
  cardImg.src = base64;
  cardImg.classList.remove('hidden');
  document.getElementById('cardFacePlaceholder').classList.add('hidden');

  const pill = document.getElementById('faceStatusPill');
  pill.className = 'inline-flex items-center space-x-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800 mb-1';
  pill.innerHTML = '<span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span><span>อัปโหลดใบหน้าเรียบร้อย</span>';

  document.getElementById('clearImageBtn').classList.remove('hidden');
  syncSidebarPreview();
}

function clearImage() {
  document.getElementById('faceImageFileInput').value = '';
  document.getElementById('faceImageBase64').value = '';

  const sideImg = document.getElementById('sidebarAvatarPreview');
  if (sideImg) sideImg.classList.add('hidden');
  const sidePh = document.getElementById('sidebarPlaceholder');
  if (sidePh) sidePh.classList.remove('hidden');

  document.getElementById('cardFacePreview').classList.add('hidden');
  document.getElementById('cardFacePlaceholder').classList.remove('hidden');

  const pill = document.getElementById('faceStatusPill');
  pill.className = 'inline-flex items-center space-x-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 mb-1';
  pill.innerHTML = '<span class="w-1.5 h-1.5 rounded-full bg-slate-400"></span><span>ยังไม่ลงทะเบียนใบหน้า</span>';

  document.getElementById('clearImageBtn').classList.add('hidden');
  syncSidebarPreview();
}

function getFormData() {
  const personCode = document.getElementById('personCode').value.trim();
  const personName = document.getElementById('personName').value.trim();
  const pendingPlate = document.getElementById('plateTagInput').value.trim();
  const accessStr = document.getElementById('accessLevelIds').value.trim();
  const accessNamesEl = document.getElementById('accessLevelNames');
  const accessNameStr = accessNamesEl ? accessNamesEl.value.trim() : '';
  const startDateTime = document.getElementById('startDateTime').value;
  const endDateTime = document.getElementById('endDateTime').value;
  const faceImage = document.getElementById('faceImageBase64').value;

  const payload = { personCode, personName };

  const plates = [...plateTags];
  if (pendingPlate) {
    pendingPlate.split(',').map(s => s.trim()).filter(Boolean).forEach(p => {
      if (!plates.includes(p)) plates.push(p);
    });
  }
  if (plates.length > 0) payload.licensePlateTexts = plates;

  if (accessStr) {
    payload.accessLevelIds = accessStr.split(',').map(s => s.trim()).filter(Boolean);
  }
  if (accessNameStr) {
    payload.accessLevelNames = accessNameStr.split(',').map(s => s.trim()).filter(Boolean);
  }
  const formatDT = (val) => {
    if (!val) return '';
    if (val.length === 16) return val + ':00+07:00';
    if (val.length === 19) return val + '+07:00';
    return val;
  };
  if (startDateTime) payload.startDateTime = formatDT(startDateTime);
  if (endDateTime) payload.endDateTime = formatDT(endDateTime);
  if (faceImage) payload.faceImage = faceImage;

  return payload;
}

async function submitUpsert() {
  const payload = getFormData();
  if (!payload.personCode) {
    alert('กรุณากรอก Person Code');
    return;
  }
  const res = await executeRequest('/api/people/upsert', 'POST', payload);
  await loadPeopleList();
  if (res && res.success) {
    switchPage('list');
  }
}

async function submitCreate() {
  const payload = getFormData();
  if (!payload.personCode || !payload.personName) {
    alert('กรุณากรอก Person Code และ ชื่อ-นามสกุล');
    return;
  }
  const res = await executeRequest('/api/people', 'POST', payload);
  await loadPeopleList();
  if (res && res.success) {
    switchPage('list');
  }
}

async function deleteCurrentPerson() {
  const code = document.getElementById('personCode').value.trim();
  if (!code) return;
  if (!confirm(`ยืนยันการ Remove (Check-Out) ${code} ออกจาก HikCentral Pro หรือไม่?`)) return;

  const res = await executeRequest(`/api/people/${encodeURIComponent(code)}/remove`, 'POST', null);
  await loadPeopleList();
  if (res && res.success) {
    switchPage('list');
  }
}

async function executeRequest(url, method, body) {
  const startTime = performance.now();
  const output = document.getElementById('responseOutput');
  const statusBadge = document.getElementById('responseStatusBadge');
  const timeBadge = document.getElementById('responseTimeBadge');

  output.innerText = 'Sending request...';

  try {
    const opts = {
      method,
      headers: { 'Content-Type': 'application/json' }
    };
    if (body) opts.body = JSON.stringify(body);

    const res = await apiFetch(url, opts);
    const duration = Math.round(performance.now() - startTime);
    const json = await res.json();

    statusBadge.classList.remove('hidden');
    if (res.ok) {
      statusBadge.className = 'px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200';
      statusBadge.innerText = `${res.status} OK`;
    } else {
      statusBadge.className = 'px-2.5 py-0.5 rounded-full text-xs font-semibold bg-rose-50 text-rose-700 border border-rose-200';
      statusBadge.innerText = `${res.status} Error`;
    }
    timeBadge.innerText = `${duration}ms`;

    output.innerText = JSON.stringify(json, null, 2);
    return json;
  } catch (err) {
    const duration = Math.round(performance.now() - startTime);
    statusBadge.className = 'px-2.5 py-0.5 rounded-full text-xs font-semibold bg-rose-50 text-rose-700 border border-rose-200';
    statusBadge.innerText = 'Network Error';
    timeBadge.innerText = `${duration}ms`;
    output.innerText = JSON.stringify({ error: err.message }, null, 2);
    return null;
  }
}

function changePage(delta) {
  const next = currentPage + delta;
  if (next >= 1 && next <= totalPages) {
    currentPage = next;
    loadPeopleList();
  }
}

function changePageSize() {
  pageSize = parseInt(document.getElementById('pageSizeSelect').value, 10) || 10;
  currentPage = 1;
  loadPeopleList();
}

async function loadPeopleList() {
  try {
    const res = await apiFetch(`/api/people?page=${currentPage}&limit=${pageSize}`);
    const json = await res.json();
    if (!res.ok || json.success === false) {
      document.getElementById('peopleTableBody').innerHTML =
        `<tr><td colspan="6" class="text-center py-8 text-rose-500">โหลดข้อมูลไม่สำเร็จ: ${json.message || res.statusText}</td></tr>`;
      return;
    }
    allPeople = Array.isArray(json.data) ? json.data : [];

    const pageInfo = json.page || {};
    currentPage = pageInfo.current_page || currentPage;
    totalPages = pageInfo.total_pages || 1;
    const totalRows = pageInfo.total_rows != null ? pageInfo.total_rows : allPeople.length;

    document.getElementById('totalRowsText').innerText = totalRows;
    document.getElementById('currentPageText').innerText = currentPage;
    document.getElementById('totalPagesText').innerText = totalPages;
    document.getElementById('prevPageBtn').disabled = currentPage <= 1;
    document.getElementById('nextPageBtn').disabled = currentPage >= totalPages;
    document.getElementById('sidebarPeopleCount').innerText = totalRows;

    filterPeopleTable();
  } catch (err) {
    document.getElementById('peopleTableBody').innerHTML =
      `<tr><td colspan="6" class="text-center py-8 text-rose-500">โหลดข้อมูลไม่สำเร็จ: ${err.message}</td></tr>`;
  }
}

function filterPeopleTable() {
  const keyword = (document.getElementById('tableSearchInput').value || '').toLowerCase().trim();
  const filtered = allPeople.filter(p =>
    !keyword ||
    (p.personCode && p.personCode.toLowerCase().includes(keyword)) ||
    (p.personName && p.personName.toLowerCase().includes(keyword))
  );

  document.getElementById('peopleCountBadge').innerText = filtered.length;
  const tbody = document.getElementById('peopleTableBody');

  if (filtered.length === 0) {
    tbody.innerHTML = `<tr><td colspan="6" class="text-center py-10 text-slate-400">ไม่พบข้อมูลบุคคลในระบบ</td></tr>`;
    return;
  }

  tbody.innerHTML = filtered.map(p => {
    const initial = (p.personName || p.personCode || '?').charAt(0).toUpperCase();
    const plates = (p.licensePlateTexts && p.licensePlateTexts.length > 0)
      ? p.licensePlateTexts.map(pl => `<span class="inline-flex items-center px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 text-[11px] font-medium mr-1">${pl}</span>`).join('')
      : '<span class="text-slate-300 dark:text-slate-600">-</span>';

    const accessList = [
      ...(p.accessLevelIds || []).map(id => `Level #${id}`)
    ];
    const accessBadges = accessList.length > 0
      ? accessList.map(d => `<span class="inline-flex items-center px-2 py-0.5 rounded-md bg-blue-50 dark:bg-blue-950/60 text-blue-700 dark:text-sky-300 border border-blue-100 dark:border-blue-800 text-[11px] mr-1">${d}</span>`).join('')
      : '<span class="text-slate-300 dark:text-slate-600">-</span>';

    const faceBadge = p.hasFaceImage
      ? '<span class="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800"><i class="fa-solid fa-check text-[9px]"></i><span>มีใบหน้า</span></span>'
      : '<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] bg-slate-100 dark:bg-slate-800 text-slate-400">ไม่มี</span>';

    return `
      <tr class="hover:bg-blue-50/40 dark:hover:bg-slate-800/40 transition">
        <td class="py-3.5 px-6">
          <div class="flex items-center space-x-3">
            <div class="w-9 h-9 rounded-full bg-gradient-to-tr from-blue-600 to-cyan-500 text-white font-bold text-xs flex items-center justify-center shrink-0">
              ${initial}
            </div>
            <div>
              <div class="font-semibold text-slate-900 dark:text-white">${p.personName || '-'}</div>
              <div class="text-[11px] text-emerald-600 dark:text-emerald-400 font-medium">${p.status || 'ACTIVE'}</div>
            </div>
          </div>
        </td>
        <td class="py-3.5 px-4 font-mono font-medium text-slate-700 dark:text-slate-300">${p.personCode}</td>
        <td class="py-3.5 px-4">${plates}</td>
        <td class="py-3.5 px-4 max-w-xs truncate">${accessBadges}</td>
        <td class="py-3.5 px-4 text-center">${faceBadge}</td>
        <td class="py-3.5 px-6 text-right space-x-1.5">
          <button type="button" onclick="selectPerson('${p.personCode}')" class="px-3 py-1.5 rounded-xl bg-blue-50 dark:bg-blue-950/60 hover:bg-blue-100 text-blue-600 dark:text-sky-400 text-xs font-medium transition">
            <i class="fa-solid fa-pen-to-square mr-1"></i>แก้ไข
          </button>
          <button type="button" onclick="deletePersonDirect('${p.personCode}')" title="Check-Out & Remove" class="px-3 py-1.5 rounded-xl bg-rose-50 dark:bg-rose-950/60 hover:bg-rose-100 text-rose-600 dark:text-rose-400 text-xs font-medium transition">
            <i class="fa-solid fa-right-from-bracket mr-1"></i>Remove
          </button>
        </td>
      </tr>
    `;
  }).join('');
}

async function selectPerson(code) {
  const data = await executeRequest(`/api/people/${encodeURIComponent(code)}`, 'GET', null);
  if (data && data.data) {
    populateForm(data.data);
    document.getElementById('upsertPageTitle').innerText = `แก้ไขข้อมูล: ${data.data.personName || code}`;
    document.getElementById('upsertDeleteBtn').classList.remove('hidden');
    switchPage('upsert');
  }
}

async function deletePersonDirect(code) {
  if (!confirm(`ยืนยันการ Remove (Check-Out) ${code} ออกจาก HikCentral Pro หรือไม่?`)) return;
  await executeRequest(`/api/people/${encodeURIComponent(code)}/remove`, 'POST', null);
  loadPeopleList();
}

function populateForm(p) {
  document.getElementById('personCode').value = p.personCode || '';
  document.getElementById('personName').value = p.personName || '';
  document.getElementById('accessLevelIds').value = (p.accessLevelIds || []).join(', ');

  plateTags = [...(p.licensePlateTexts || [])];
  renderPlateTags();

  const toISOStr = (dStr) => {
    if (!dStr) return '';
    const d = new Date(dStr);
    if (isNaN(d.getTime())) return '';
    const pad = n => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
  };

  if (p.startDateTime) document.getElementById('startDateTime').value = toISOStr(p.startDateTime);
  if (p.endDateTime) document.getElementById('endDateTime').value = toISOStr(p.endDateTime);

  if (p.faceImage) {
    let base64 = p.faceImage;
    if (!base64.startsWith('data:image')) {
      base64 = 'data:image/jpeg;base64,' + base64;
    }
    setPreviewImage(base64);
  } else {
    clearImage();
  }
  syncSidebarPreview();
}

function resetForm() {
  document.getElementById('personCode').value = '';
  document.getElementById('personName').value = '';
  document.getElementById('plateTagInput').value = '';
  document.getElementById('accessLevelIds').value = '';
  const accessNamesEl = document.getElementById('accessLevelNames');
  if (accessNamesEl) accessNamesEl.value = '';
  plateTags = [];
  renderPlateTags();
  clearImage();
  setDefaultDates();
  syncSidebarPreview();
}

// Access Levels List
function changeAccessLevelPage(delta) {
  const next = alCurrentPage + delta;
  if (next >= 1 && next <= alTotalPages) {
    alCurrentPage = next;
    loadAccessLevels();
  }
}

function changeAccessLevelPageSize() {
  alPageSize = parseInt(document.getElementById('alPageSizeSelect').value, 10) || 10;
  alCurrentPage = 1;
  loadAccessLevels();
}

async function loadAccessLevels() {
  const tbody = document.getElementById('accessLevelsTableBody');
  const typeEl = document.getElementById('accessLevelTypeSelect');
  const searchEl = document.getElementById('accessLevelSearchInput');
  const typeVal = typeEl ? typeEl.value : '2';
  const searchVal = searchEl ? searchEl.value.trim() : '';

  if (tbody) {
    tbody.innerHTML = `<tr><td colspan="6" class="text-center py-10 text-slate-400"><i class="fa-solid fa-spinner fa-spin mr-2"></i>กำลังโหลดข้อมูล...</td></tr>`;
  }

  try {
    const params = new URLSearchParams({
      page: String(alCurrentPage),
      limit: String(alPageSize),
      type: String(typeVal),
    });
    if (searchVal) params.set('search', searchVal);

    const res = await apiFetch(`/api/access-levels?${params.toString()}`);
    const json = await res.json();
    if (!res.ok || json.success === false) {
      tbody.innerHTML = `<tr><td colspan="6" class="text-center py-8 text-rose-500">โหลดข้อมูลไม่สำเร็จ: ${json.message || res.statusText}</td></tr>`;
      return;
    }

    const items = Array.isArray(json.data) ? json.data : [];
    const pageInfo = json.page || {};
    alCurrentPage = pageInfo.current_page || alCurrentPage;
    alTotalPages = pageInfo.total_pages || 1;
    const totalRows = pageInfo.total_rows != null ? pageInfo.total_rows : items.length;

    document.getElementById('accessLevelCountBadge').innerText = totalRows;
    document.getElementById('sidebarAccessLevelCount').innerText = totalRows;
    document.getElementById('alTotalRowsText').innerText = totalRows;
    document.getElementById('alCurrentPageText').innerText = alCurrentPage;
    document.getElementById('alTotalPagesText').innerText = alTotalPages;
    document.getElementById('alPrevPageBtn').disabled = alCurrentPage <= 1;
    document.getElementById('alNextPageBtn').disabled = alCurrentPage >= alTotalPages;

    if (items.length === 0) {
      tbody.innerHTML = `<tr><td colspan="6" class="text-center py-10 text-slate-400">ไม่พบ Access Level ในระบบ</td></tr>`;
      return;
    }

    tbody.innerHTML = items.map(item => {
      const id = item.privilegeGroupId || '-';
      const name = item.privilegeGroupName || '-';
      const desc = item.description ? `<div class="text-[11px] text-slate-400 mt-0.5">${item.description}</div>` : '';
      const schedule = item.scheduleName || (item.scheduleCode ? `Code #${item.scheduleCode}` : '-');
      const elements = Array.isArray(item.elements) ? item.elements : [];
      const elementBadges = elements.length > 0
        ? elements.map(el => `<span class="inline-flex items-center px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 text-[11px] mr-1 mb-1">${el.name || ('ID ' + el.id)}${el.areaName ? ' (' + el.areaName + ')' : ''}</span>`).join('')
        : '<span class="text-slate-300 dark:text-slate-600">-</span>';
      const defaultBadge = item.isDefault === 1
        ? '<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800">Default</span>'
        : '<span class="text-slate-300 dark:text-slate-600">-</span>';
      const safeName = String(name).replace(/'/g, "\\'");
      const safeId = String(id).replace(/'/g, "\\'");

      return `
        <tr class="hover:bg-blue-50/40 dark:hover:bg-slate-800/40 transition">
          <td class="py-3.5 px-6 font-mono font-bold text-blue-600 dark:text-sky-400">${id}</td>
          <td class="py-3.5 px-4">
            <div class="font-semibold text-slate-900 dark:text-white">${name}</div>
            ${desc}
          </td>
          <td class="py-3.5 px-4 text-slate-600 dark:text-slate-300">${schedule}</td>
          <td class="py-3.5 px-4 max-w-xs">${elementBadges}</td>
          <td class="py-3.5 px-4 text-center">${defaultBadge}</td>
          <td class="py-3.5 px-6 text-right">
            <button type="button" onclick="useAccessLevel('${safeId}', '${safeName}')"
              class="px-3 py-1.5 rounded-lg text-[11px] font-medium bg-blue-50 dark:bg-blue-950/60 text-blue-600 dark:text-sky-300 border border-blue-200 dark:border-blue-800 hover:bg-blue-600 hover:text-white transition">
              <i class="fa-solid fa-plus mr-1"></i>ใช้สิทธิ์นี้
            </button>
          </td>
        </tr>
      `;
    }).join('');
  } catch (err) {
    tbody.innerHTML = `<tr><td colspan="6" class="text-center py-8 text-rose-500">โหลดข้อมูลไม่สำเร็จ: ${err.message}</td></tr>`;
  }
}

function useAccessLevel(id, name) {
  openUpsertPageNew();
  document.getElementById('accessLevelNames').value = name || '';
  document.getElementById('accessLevelIds').value = id || '';
  syncSidebarPreview();
}

// Settings (config.json Live Editor)
function toggleSecretVisibility() {
  const input = document.getElementById('settingSecret');
  const icon = document.getElementById('secretEyeIcon');
  if (!input) return;
  if (input.type === 'password') {
    input.type = 'text';
    if (icon) icon.className = 'fa-regular fa-eye-slash text-xs';
  } else {
    input.type = 'password';
    if (icon) icon.className = 'fa-regular fa-eye text-xs';
  }
}

function showSettingsStatus(isSuccess, message) {
  const banner = document.getElementById('settingsStatusBanner');
  if (!banner) return;
  banner.classList.remove('hidden');
  if (isSuccess) {
    banner.className = 'rounded-2xl px-4 py-3 text-xs font-medium bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800';
  } else {
    banner.className = 'rounded-2xl px-4 py-3 text-xs font-medium bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 border border-rose-200 dark:border-rose-800';
  }
  banner.innerText = message;
}

function getSettingsPayload() {
  return {
    baseUrl: (document.getElementById('settingBaseUrl').value || '').trim(),
    apiKey: (document.getElementById('settingApiKey').value || '').trim(),
    secret: (document.getElementById('settingSecret').value || '').trim(),
    timeoutSeconds: parseInt(document.getElementById('settingTimeout').value, 10) || 30,
    debug: !!document.getElementById('settingDebug').checked,
  };
}

async function loadSettings() {
  const res = await executeRequest('/api/settings', 'GET', null);
  if (res && res.success && res.data) {
    document.getElementById('settingBaseUrl').value = res.data.baseUrl || '';
    document.getElementById('settingApiKey').value = res.data.apiKey || '';
    document.getElementById('settingSecret').value = res.data.secret || '';
    document.getElementById('settingTimeout').value = res.data.timeoutSeconds || 30;
    document.getElementById('settingDebug').checked = !!res.data.debug;
    const pathEl = document.getElementById('settingConfigFilePath');
    if (pathEl && res.data.configFile) {
      pathEl.innerText = res.data.configFile;
    }
  }
}

async function testSettingsConnection() {
  const payload = getSettingsPayload();
  if (!payload.baseUrl) {
    showSettingsStatus(false, 'กรุณากรอก HikCentral Base URL');
    return;
  }
  showSettingsStatus(true, 'กำลังทดสอบการเชื่อมต่อ...');
  const res = await executeRequest('/api/settings/test', 'POST', payload);
  if (res && res.success) {
    showSettingsStatus(true, res.message || 'เชื่อมต่อ HikCentral Pro สำเร็จ');
  } else {
    showSettingsStatus(false, (res && res.message) || 'เชื่อมต่อไม่สำเร็จ');
  }
}

async function saveSettings() {
  const payload = getSettingsPayload();
  if (!payload.baseUrl) {
    showSettingsStatus(false, 'กรุณากรอก HikCentral Base URL');
    return;
  }
  const res = await executeRequest('/api/settings', 'PUT', payload);
  if (res && res.success) {
    showSettingsStatus(true, 'บันทึก config.json และอัปเดตระบบทันทีเรียบร้อยแล้ว');
    checkHealth();
  } else {
    showSettingsStatus(false, (res && res.message) || 'บันทึกไม่สำเร็จ');
  }
}
