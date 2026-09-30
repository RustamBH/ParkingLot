'use strict';

// ---------- API ----------

const API = '/api/v1';

// Переводы серверных ошибок; сопоставление по началу/вхождению текста
const ERROR_TEXT = [
  ['no available spots', 'На парковке нет свободных мест'],
  ['active ticket already exists', 'У этой машины уже есть активный билет'],
  ['ticket is not active', 'Билет уже закрыт'],
  ['get ticket', 'Билет не найден'],
  ['get parking', 'Парковка не найдена'],
  ['record not found', 'Не найдено'],
  ['plate_number is required', 'Укажите госномер'],
  ['parking_id is required', 'Выберите парковку'],
  ['rate_type must be', 'Неизвестный тариф'],
  ['internal server error', 'Внутренняя ошибка сервера'],
];

class ApiError extends Error {
  constructor(status, raw) {
    const hit = ERROR_TEXT.find(([key]) => raw.includes(key));
    super(hit ? hit[1] : raw);
    this.status = status;
    this.raw = raw;
  }
}

async function api(path, { method = 'GET', body } = {}) {
  let res;
  try {
    res = await fetch(API + path, {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, 'Сервер недоступен');
  }
  const text = await res.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { /* не JSON */ }
  if (!res.ok) {
    throw new ApiError(res.status, (data && data.error) || `HTTP ${res.status}`);
  }
  return data;
}

// ---------- Утилиты ----------

const $ = (sel, root = document) => root.querySelector(sel);

// el('div', {class: 'x'}, 'text', child) — безопасное построение DOM без innerHTML
function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'class') node.className = v;
    else if (k.startsWith('on')) node.addEventListener(k.slice(2), v);
    else node.setAttribute(k, v === true ? '' : v);
  }
  for (const c of children.flat()) {
    if (c == null || c === false) continue;
    node.append(c instanceof Node ? c : document.createTextNode(String(c)));
  }
  return node;
}

const money = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 2 });
const dateTime = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' });
const fmtDate = (s) => (s ? dateTime.format(new Date(s)) : '—');

const RATE_NAMES = { minute: 'Поминутный', hourly: 'Почасовой', daily: 'Посуточный', nightly: 'Ночной' };
const rateName = (r) => RATE_NAMES[r] || r;

function fmtDuration(min) {
  if (min < 1) return 'меньше минуты';
  const d = Math.floor(min / 1440);
  const h = Math.floor((min % 1440) / 60);
  const m = min % 60;
  return [d && `${d} д`, h && `${h} ч`, m && `${m} мин`].filter(Boolean).join(' ');
}

function plural(n, one, few, many) {
  const n10 = n % 10, n100 = n % 100;
  if (n10 === 1 && n100 !== 11) return one;
  if (n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14)) return few;
  return many;
}

// расстояние по сфере, км (API расстояние не возвращает)
function distanceKm(lat1, lon1, lat2, lon2) {
  const rad = (x) => (x * Math.PI) / 180;
  const dLat = rad(lat2 - lat1), dLon = rad(lon2 - lon1);
  const a = Math.sin(dLat / 2) ** 2 + Math.cos(rad(lat1)) * Math.cos(rad(lat2)) * Math.sin(dLon / 2) ** 2;
  return 6371 * 2 * Math.asin(Math.sqrt(a));
}

const normalizePlate = (s) => s.trim().toUpperCase().replace(/\s+/g, '');

let toastTimer;
function toast(message, ok = false) {
  const t = $('#toast');
  t.textContent = message;
  t.classList.toggle('toast--ok', ok);
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, 4000);
}

// блокирует кнопку формы на время запроса
async function withBusy(form, fn) {
  const btn = $('button[type=submit]', form);
  btn.disabled = true;
  try { return await fn(); } finally { btn.disabled = false; }
}

// ---------- Локальные билеты (только для удобства, источник правды — сервер) ----------

const STORE_KEY = 'parking-mvp:tickets';

function loadMyTickets() {
  try { return JSON.parse(localStorage.getItem(STORE_KEY)) || []; } catch { return []; }
}
function saveMyTickets(list) {
  try { localStorage.setItem(STORE_KEY, JSON.stringify(list)); } catch { /* приватный режим */ }
}
function rememberTicket(t) {
  saveMyTickets([t, ...loadMyTickets().filter((x) => x.ticket_number !== t.ticket_number)].slice(0, 20));
  renderMyTickets();
}
function forgetTicket(number) {
  saveMyTickets(loadMyTickets().filter((x) => x.ticket_number !== number));
  renderMyTickets();
}

// ---------- Состояние ----------

const state = {
  parkings: [],         // последний результат поиска
  parkingNames: new Map(), // id → название, для истории
  origin: null,         // точка поиска
};

// ---------- Health ----------

async function checkHealth() {
  const badge = $('#health');
  try {
    await api('/health');
    badge.className = 'health health--ok';
    badge.textContent = 'API доступен';
  } catch {
    badge.className = 'health health--down';
    badge.textContent = 'API недоступен';
  }
}

// ---------- Парковки рядом ----------

async function searchNearby() {
  const form = $('#nearby-form');
  if (!form.reportValidity()) return;
  const f = new FormData(form);
  const lat = Number(f.get('lat')), lon = Number(f.get('lon')), radius = Number(f.get('radius_km'));
  const status = $('#nearby-status');

  await withBusy(form, async () => {
    status.textContent = 'Ищем…';
    try {
      const qs = new URLSearchParams({ lat, lon, radius_km: radius, limit: 50 });
      const data = await api(`/parkings/nearby?${qs}`);
      state.parkings = data.parkings || [];
      state.origin = { lat, lon };
      state.parkings.forEach((p) => state.parkingNames.set(p.id, p.name));
      const n = state.parkings.length;
      status.textContent = n
        ? `Найдено ${n} ${plural(n, 'парковка', 'парковки', 'парковок')} в радиусе ${radius} км`
        : `В радиусе ${radius} км парковок нет — увеличьте радиус`;
      renderParkings();
      renderParkingSelect();
    } catch (e) {
      status.textContent = '';
      toast(e.message);
    }
  });
}

function renderParkings() {
  const list = $('#parkings');
  const tpl = $('#parking-tpl');
  const selected = $('#entry-form').parking_id.value;
  list.replaceChildren();

  for (const p of state.parkings) {
    const node = tpl.content.firstElementChild.cloneNode(true);
    const ratio = p.total_spots > 0 ? p.free_spots / p.total_spots : 0;
    $('.parking__name', node).textContent = p.name;
    $('.parking__id', node).textContent = `#${p.id}`;
    $('.parking__address', node).textContent = p.address || 'Адрес не указан';
    $('.parking__spots', node).textContent = `Свободно ${p.free_spots} из ${p.total_spots}`;
    if (state.origin) {
      const d = distanceKm(state.origin.lat, state.origin.lon, p.latitude, p.longitude);
      $('.parking__distance', node).textContent = d < 1 ? `${Math.round(d * 1000)} м` : `${d.toFixed(1)} км`;
    }
    const fill = $('.meter__fill', node);
    fill.style.width = `${Math.round(ratio * 100)}%`;
    fill.classList.toggle('is-empty', p.free_spots <= 0);
    fill.classList.toggle('is-low', p.free_spots > 0 && ratio < 0.15);
    node.classList.toggle('is-selected', String(p.id) === selected);

    const btn = $('.parking__enter', node);
    btn.disabled = p.free_spots <= 0;
    btn.textContent = p.free_spots <= 0 ? 'Мест нет' : 'Заехать';
    btn.addEventListener('click', () => {
      switchTab('entry');
      $('#entry-form').parking_id.value = String(p.id);
      renderParkings();
      $('#entry-form').plate_number.focus();
    });
    list.append(node);
  }
}

function renderParkingSelect() {
  const select = $('#entry-form').parking_id;
  const current = select.value;
  select.replaceChildren(
    el('option', { value: '' }, state.parkings.length ? '— выберите парковку —' : '— найдите парковки слева —'),
    ...state.parkings.map((p) =>
      el('option', { value: p.id, disabled: p.free_spots <= 0 },
        `${p.name} — свободно ${p.free_spots}/${p.total_spots}`)),
  );
  if (state.parkings.some((p) => String(p.id) === current)) select.value = current;
}

function locate() {
  if (!navigator.geolocation) return toast('Браузер не поддерживает геолокацию');
  const btn = $('#locate');
  btn.disabled = true;
  navigator.geolocation.getCurrentPosition(
    (pos) => {
      btn.disabled = false;
      const form = $('#nearby-form');
      form.lat.value = pos.coords.latitude.toFixed(5);
      form.lon.value = pos.coords.longitude.toFixed(5);
      searchNearby();
    },
    () => {
      btn.disabled = false;
      toast('Не удалось определить местоположение');
    },
    { timeout: 10000 },
  );
}

// ---------- Заезд ----------

async function entry(e) {
  e.preventDefault();
  const form = e.target;
  const f = new FormData(form);
  const body = {
    parking_id: Number(f.get('parking_id')),
    plate_number: normalizePlate(f.get('plate_number')),
    rate_type: f.get('rate_type'),
  };
  if (f.get('camera_id')) body.camera_id = f.get('camera_id').trim();
  if (f.get('photo_url')) body.photo_url = f.get('photo_url').trim();

  await withBusy(form, async () => {
    try {
      const t = await api('/tickets/entry', { method: 'POST', body });
      rememberTicket({
        ticket_number: t.ticket_number,
        plate_number: t.plate_number,
        parking_id: t.parking_id,
        rate_type: t.rate_type,
        entry_time: t.entry_time,
      });
      showEntryResult(t);
      form.plate_number.value = '';
      toast('Билет выдан', true);
      refreshParkings();
    } catch (err) {
      toast(err.message);
    }
  });
}

function showEntryResult(t) {
  const copyBtn = el('button', { type: 'button', class: 'btn btn--ghost btn--sm' }, 'Скопировать номер');
  copyBtn.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(t.ticket_number);
      toast('Номер билета скопирован', true);
    } catch {
      toast('Не удалось скопировать');
    }
  });

  $('#entry-result').replaceChildren(
    el('div', { class: 'result result--ok' },
      el('div', { class: 'result__title' }, 'Билет выдан'),
      el('dl', {},
        el('dt', {}, 'Билет'), el('dd', { class: 'ticket-number' }, t.ticket_number),
        el('dt', {}, 'Госномер'), el('dd', {}, t.plate_number),
        el('dt', {}, 'Парковка'), el('dd', {}, state.parkingNames.get(t.parking_id) || `#${t.parking_id}`),
        el('dt', {}, 'Тариф'), el('dd', {}, rateName(t.rate_type)),
        el('dt', {}, 'Заезд'), el('dd', {}, fmtDate(t.entry_time)),
      ),
      el('div', { class: 'result__actions' },
        copyBtn,
        el('button', { type: 'button', class: 'btn btn--sm', onclick: () => startExit(t.ticket_number) }, 'Перейти к выезду'),
      ),
    ),
  );
}

// убирает карточку «Билет выдан», если этот билет уже закрыт
function clearEntryResult(number) {
  const shown = $('#entry-result .ticket-number');
  if (shown && shown.textContent === number) $('#entry-result').replaceChildren();
}

// ---------- Выезд ----------

function startExit(number) {
  switchTab('exit');
  const form = $('#exit-form');
  form.ticket_number.value = number;
  form.ticket_number.focus();
}

async function exit(e) {
  e.preventDefault();
  const form = e.target;
  const number = form.ticket_number.value.trim();

  await withBusy(form, async () => {
    try {
      const r = await api('/tickets/exit', { method: 'POST', body: { ticket_number: number } });
      forgetTicket(r.ticket_number);
      clearEntryResult(r.ticket_number);
      form.ticket_number.value = '';
      $('#exit-result').replaceChildren(
        el('div', { class: 'result result--ok' },
          el('div', { class: 'result__title' }, 'К оплате'),
          el('div', { class: 'result__total' }, money.format(r.total_cost)),
          el('dl', {},
            el('dt', {}, 'Билет'), el('dd', { class: 'ticket-number' }, r.ticket_number),
            el('dt', {}, 'Госномер'), el('dd', {}, r.plate_number),
            el('dt', {}, 'Тариф'), el('dd', {}, rateName(r.rate_type)),
            el('dt', {}, 'Заезд'), el('dd', {}, fmtDate(r.entry_time)),
            el('dt', {}, 'Выезд'), el('dd', {}, fmtDate(r.exit_time)),
            el('dt', {}, 'Стоянка'), el('dd', {}, fmtDuration(r.duration_min)),
          ),
        ),
      );
      toast('Выезд оформлен', true);
      refreshParkings();
    } catch (err) {
      // закрытый или несуществующий билет больше не храним локально
      if (err.status === 409 || err.status === 404) forgetTicket(number);
      $('#exit-result').replaceChildren();
      toast(err.message);
    }
  });
}

function renderMyTickets() {
  const list = $('#my-tickets');
  const tickets = loadMyTickets();
  if (!tickets.length) {
    list.replaceChildren(el('li', { class: 'empty' }, 'Нет активных билетов'));
    return;
  }
  list.replaceChildren(...tickets.map((t) =>
    el('li', {},
      el('div', {},
        el('div', {}, el('strong', {}, t.plate_number), ' · ', rateName(t.rate_type)),
        el('div', { class: 'muted ticket-number' }, t.ticket_number),
        el('div', { class: 'muted' }, `с ${fmtDate(t.entry_time)}`),
      ),
      el('button', { type: 'button', class: 'btn btn--sm', onclick: () => startExit(t.ticket_number) }, 'Выезд'),
    )));
}

// ---------- История ----------

async function history(e) {
  e.preventDefault();
  const form = e.target;
  const plate = normalizePlate(form.plate.value);
  const out = $('#history-result');

  await withBusy(form, async () => {
    try {
      const data = await api(`/tickets/history?${new URLSearchParams({ plate, limit: 100 })}`);
      const tickets = data.tickets || [];
      if (!tickets.length) {
        out.replaceChildren(el('p', { class: 'empty-state' }, `По номеру ${plate} поездок нет`));
        return;
      }
      const total = tickets.reduce((s, t) => s + (t.total_cost || 0), 0);
      out.replaceChildren(
        el('p', { class: 'empty-state' },
          `${tickets.length} ${plural(tickets.length, 'поездка', 'поездки', 'поездок')}, всего оплачено ${money.format(total)}`),
        el('div', { class: 'table-wrap' },
          el('table', {},
            el('thead', {}, el('tr', {},
              el('th', {}, 'Статус'), el('th', {}, 'Парковка'), el('th', {}, 'Заезд'),
              el('th', {}, 'Выезд'), el('th', {}, 'Тариф'), el('th', {}, 'Сумма'), el('th', {}, 'Билет'))),
            el('tbody', {}, tickets.map((t) => el('tr', {},
              el('td', {}, t.is_active
                ? el('span', { class: 'badge badge--active' }, 'на парковке')
                : el('span', { class: 'badge badge--closed' }, 'завершена')),
              el('td', {}, state.parkingNames.get(t.parking_id) || `#${t.parking_id}`),
              el('td', {}, fmtDate(t.entry_time)),
              el('td', {}, fmtDate(t.exit_time)),
              el('td', {}, rateName(t.rate_type)),
              el('td', { class: 'num' }, t.is_active ? '—' : money.format(t.total_cost)),
              el('td', { class: 'ticket-number' }, t.ticket_number || t.number),
            ))),
          ),
        ),
      );
    } catch (err) {
      out.replaceChildren();
      toast(err.message);
    }
  });
}

// ---------- Вкладки ----------

function switchTab(name) {
  document.querySelectorAll('.tab').forEach((t) => {
    const active = t.dataset.tab === name;
    t.classList.toggle('is-active', active);
    t.setAttribute('aria-selected', String(active));
  });
  document.querySelectorAll('.tabpanel').forEach((p) => { p.hidden = p.dataset.panel !== name; });
}

// тихо обновляет список после заезда/выезда, чтобы показать новое число мест
function refreshParkings() {
  if (state.origin) searchNearby();
}

// ---------- Старт ----------

document.addEventListener('DOMContentLoaded', () => {
  document.querySelectorAll('.tab').forEach((t) => t.addEventListener('click', () => switchTab(t.dataset.tab)));
  $('#nearby-form').addEventListener('submit', (e) => { e.preventDefault(); searchNearby(); });
  $('#locate').addEventListener('click', locate);
  $('#entry-form').addEventListener('submit', entry);
  $('#entry-form').parking_id.addEventListener('change', renderParkings);
  $('#exit-form').addEventListener('submit', exit);
  $('#history-form').addEventListener('submit', history);

  renderMyTickets();
  checkHealth();
  setInterval(checkHealth, 15000);
  searchNearby();
});
