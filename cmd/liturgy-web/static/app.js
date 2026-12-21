"use strict";

const form = document.querySelector("#settings");
const fields = form.elements;
const pages = document.querySelector("#pages");
const links = document.querySelector("#links");
const pad = n => String(n).padStart(2, "0");
const iso = date => date.toISOString().slice(0, 10);
const today = new Date();
fields.date.value = iso(new Date(Date.UTC(today.getFullYear(), today.getMonth(), today.getDate())));

// Preserve the same day when switching the calendar shown in the date field.
function changeStyle() {
  const date = fields.date.valueAsDate;
  if (!date) return;
  if (fields.styleDate.value === "julian") {
    const c = date.getTime() / 86400000 + 2440588 + 32082;
    const years = Math.floor((4 * c + 3) / 1461);
    const e = c - Math.floor(1461 * years / 4);
    const m = Math.floor((5 * e + 2) / 153);
    const day = e - Math.floor((153 * m + 2) / 5) + 1;
    const month = m + 3 - 12 * Math.floor(m / 10);
    fields.date.value = [years - 4800 + Math.floor(m / 10), pad(month), pad(day)].join("-");
  } else {
    const y = date.getUTCFullYear() - (date.getUTCMonth() < 2 ? 1 : 0);
    date.setUTCDate(date.getUTCDate() + Math.floor(y / 100) - Math.floor(y / 400) - 2);
    fields.date.value = iso(date);
  }
}

for (let m = 0; m < 12; m++) {
  const name = new Date(2000, m, 1).toLocaleString("ru", {month:"long"});
  fields.month.add(new Option(name, pad(m + 1)));
}
function updateDays() {
  const days = new Date(2000, Number(fields.month.value), 0).getDate();
  const day = Math.min(days, Number(fields.day.value) || 1);
  fields.day.replaceChildren();
  for (let d = 1; d <= days; d++) fields.day.add(new Option(d, pad(d)));
  fields.day.value = pad(day);
}

function readCookie(name) {
  const value = document.cookie.split("; ").find(item => item.startsWith(name + "="));
  try { return value ? JSON.parse(decodeURIComponent(value.slice(name.length + 1))) : {}; }
  catch { return {}; }
}
function store(name, value) {
  document.cookie = name + "=" + encodeURIComponent(JSON.stringify(value)) +
    "; Path=/; Max-Age=31536000; SameSite=Lax" + (location.protocol === "https:" ? "; Secure" : "");
}
const preferences = Array.from(fields).filter(f => f.name && !["date", "jurisdiction"].includes(f.name));
const initial = Object.fromEntries(preferences.map(f => [f.name, f.type === "checkbox" ? f.checked : f.value]));
function save() {
  store("liturgy_profile", fields.jurisdiction.value);
  store("liturgy_" + fields.jurisdiction.value, Object.fromEntries(preferences.map(f =>
    [f.name, f.type === "checkbox" ? f.checked : f.value])));
}
function restore() {
  const previous = fields.styleDate.value;
  const settings = {...initial, ...readCookie("liturgy_" + fields.jurisdiction.value)};
  for (const f of preferences) {
    if (f.type === "checkbox") f.checked = settings[f.name] === true;
    else if (Array.from(f.options).some(o => o.value === settings[f.name])) f.value = settings[f.name];
    else f.value = initial[f.name];
  }
  updateDays();
  if (settings.day && Number(settings.day) <= fields.day.length) fields.day.value = settings.day;
  if (previous !== fields.styleDate.value) changeStyle();
  refresh();
}
function refresh() {
  const all = fields.scope.value === "all";
  fields.service.disabled = fields.standalone.disabled = all;
  fields.deacon.disabled = fields.reader.checked;
  document.querySelector("#dedication").hidden = fields.temple.value !== "calendar";
  form.querySelector("button").textContent = all ? "Показать весь круг" : "Показать службу";
}
function render() {
  const query = new URLSearchParams();
  for (const key of ["date", "mode", "lang", "lang2", "psalmody"]) query.set(key, fields[key].value);
  for (const key of ["typikon", "reader", "deacon", "standalone"]) {
    query.set(key, Number(!fields[key].disabled && fields[key].checked));
  }
  query.set("julian", Number(fields.styleDate.value === "julian"));
  const dedication = "me." + fields.month.value + "." + fields.day.value + (fields.second.checked ? "p" : "");
  query.set("temple", fields.temple.value === "calendar" ? dedication : fields.temple.value);
  const all = fields.scope.value === "all";
  const services = all ? Array.from(fields.service.options) : [fields.service.selectedOptions[0]];
  pages.replaceChildren();
  links.replaceChildren();
  const font = fields.font.value;
  for (const service of services) {
    const article = document.createElement("article");
    article.id = "service-" + service.value;
    const heading = document.createElement("h2");
    heading.textContent = service.text + " · " + fields.date.value + (query.get("julian") === "1" ? " ст. ст." : " н. ст.");
    if (all) {
      const link = document.createElement("a");
      link.href = "#" + article.id;
      link.textContent = service.text;
      links.append(link);
    }
    const frame = document.createElement("iframe");
    frame.title = service.text;
    frame.setAttribute("sandbox", "allow-same-origin");
    frame.addEventListener("load", () => {
      const doc = frame.contentDocument;
      if (!doc?.body) return;
      if (font) {
        const style = doc.createElement("style");
        style.textContent = 'body, body * {font-family: "' + font + '", "Ponomar Unicode", serif !important}';
        doc.head.append(style);
      }
      if (all) {
        const resize = () => { frame.style.height = Math.ceil(doc.body.getBoundingClientRect().height + 32) + "px"; };
        new ResizeObserver(resize).observe(doc.body);
        resize();
      }
    });
    query.set("service", service.value);
    frame.src = "/render?" + query;
    article.append(heading, frame);
    pages.append(article);
  }
}

async function start() {
  updateDays();
  const profile = readCookie("liturgy_profile");
  if (Array.from(fields.jurisdiction.options).some(o => o.value === profile)) fields.jurisdiction.value = profile;
  try {
    const response = await fetch("/temples", {signal: AbortSignal.timeout(5000)});
    if (!response.ok) throw Error();
    for (const temple of await response.json()) {
      fields.temple.add(new Option(temple.title + " · " + temple.date.split("-").reverse().join(".") + " ст. ст.", temple.id));
    }
  } catch {
    document.querySelector("#catalog").textContent = "Справочник недоступен. Можно выбрать день Минеи.";
  }
  restore();
  form.addEventListener("change", event => {
    if (event.target === fields.jurisdiction) restore();
    if (event.target === fields.styleDate) changeStyle();
    if (event.target === fields.month) updateDays();
    refresh();
    save();
  });
  form.onsubmit = event => {
    event.preventDefault();
    save();
    render();
    document.querySelector("#reading").scrollIntoView();
  };
  render();
}
start();
