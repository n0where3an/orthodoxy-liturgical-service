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
function convertDate(date, targetStyle) {
  if (!date) return "";
  if (targetStyle === "julian") {
    const c = date.getTime() / 86400000 + 2440588 + 32082;
    const years = Math.floor((4 * c + 3) / 1461);
    const e = c - Math.floor(1461 * years / 4);
    const m = Math.floor((5 * e + 2) / 153);
    const day = e - Math.floor((153 * m + 2) / 5) + 1;
    const month = m + 3 - 12 * Math.floor(m / 10);
    return [years - 4800 + Math.floor(m / 10), pad(month), pad(day)].join("-");
  } else {
    const y = date.getUTCFullYear() - (date.getUTCMonth() < 2 ? 1 : 0);
    date.setUTCDate(date.getUTCDate() + Math.floor(y / 100) - Math.floor(y / 400) - 2);
    return iso(date);
  }
}

// Cookies and the backend always use the Julian month and day.
function menaionDate() {
  const value = fields.feastStyle.value === "civil"
    ? convertDate(fields.feastDate.valueAsDate, "julian")
    : fields.feastDate.value;
  const [, month, day] = value.split("-");
  return {month, day};
}

// Menaion dates recur annually. Use a leap year for a saved February 29.
function restoreFeastDate({month, day}) {
  const year = today.getFullYear();
  fields.feastDate.value = month && day ? [year, month, day].join("-") : "";
  if (!fields.feastDate.value && month === "02" && day === "29") {
    let leap = year + 1;
    while (new Date(leap, 1, 29).getMonth() !== 1) leap++;
    fields.feastDate.value = leap + "-02-29";
  }
  if (fields.feastStyle.value === "civil") {
    fields.feastDate.value = convertDate(fields.feastDate.valueAsDate, "civil");
  }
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
const preferences = Array.from(fields).filter(f => f.name && !["date", "feastDate", "jurisdiction"].includes(f.name));
const initial = Object.fromEntries(preferences.map(f => [f.name, f.type === "checkbox" ? f.checked : f.value]));
function save() {
  store("liturgy_profile", fields.jurisdiction.value);
  const {month, day} = menaionDate();
  const settings = Object.fromEntries(preferences.map(f =>
    [f.name, f.type === "checkbox" ? f.checked : f.value]));
  store("liturgy_" + fields.jurisdiction.value, {...settings, month, day});
}
const legacyDates = new Map();
function restore() {
  const previous = fields.styleDate.value;
  const settings = {...initial, ...readCookie("liturgy_" + fields.jurisdiction.value)};
  if (settings.scope === "all") settings.service = "all"; // Migrate old profiles.
  if ("temple" in settings && settings.temple !== "calendar") {
    [settings.month, settings.day] = (legacyDates.get(settings.temple) || "").split("-");
    settings.second = false;
  }
  for (const f of preferences) {
    if (f.type === "checkbox") f.checked = settings[f.name] === true;
    else if (Array.from(f.options).some(o => o.value === settings[f.name])) f.value = settings[f.name];
    else f.value = initial[f.name];
  }
  restoreFeastDate(settings);
  if (previous !== fields.styleDate.value) fields.date.value = convertDate(fields.date.valueAsDate, fields.styleDate.value);
  refresh();
}
function refresh() {
  const all = fields.service.value === "all";
  fields.standalone.disabled = all;
  fields.deacon.disabled = fields.reader.checked;
  fields.second.disabled = !fields.feastDate.value;
  form.querySelector("button").textContent = translate(all ? "Показать весь круг" : "Показать службу");
}
function render() {
  const query = new URLSearchParams();
  for (const key of ["date", "mode", "lang", "lang2", "psalmody"]) query.set(key, fields[key].value);
  for (const key of ["typikon", "litiya", "reader", "deacon", "standalone"]) {
    query.set(key, Number(!fields[key].disabled && fields[key].checked));
  }
  query.set("julian", Number(fields.styleDate.value === "julian"));
  const {month, day} = menaionDate();
  if (month && day) query.set("temple", "me." + month + "." + day + (fields.second.checked ? "p" : ""));
  const all = fields.service.value === "all";
  const services = all ? Array.from(fields.service.options).filter(o => o.value !== "all") : [fields.service.selectedOptions[0]];
  pages.replaceChildren();
  links.replaceChildren();
  const font = fields.font.selectedOptions[0];
  const webfont = font.hasAttribute("data-webfont");
  for (const service of services) {
    const article = document.createElement("article");
    article.id = "service-" + service.value;
    const heading = document.createElement("h2");
    const caption = service.text + " · " + fields.date.value + " " + translate(query.get("julian") === "1" ? "ст. ст." : "н. ст.");
    heading.textContent = caption;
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
      const memory = doc.querySelector('meta[name="commemoration"]')?.content;
      heading.textContent = memory ? caption + " · " + memory : caption;
      frame.title = heading.textContent;
      if (font.value) {
        const style = doc.createElement("style");
        const face = webfont
          ? '@font-face {font-family: ServiceFont; src: url("/fonts/' + font.value + '.woff") format("woff"); font-display: swap}'
          : "";
        const family = webfont ? "ServiceFont" : '"' + font.value + '"';
        const target = webfont ? ':is(h1, .item, .item p, .who, .repeat):lang(cu)' : 'h1, .item, .item p, .who, .repeat';
        style.textContent = face + target + ' {font-family: ' + family + ', "Ponomar Unicode", serif !important}';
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
  const profile = readCookie("liturgy_profile");
  if (Array.from(fields.jurisdiction.options).some(o => o.value === profile)) fields.jurisdiction.value = profile;
  // Older profiles may store a named dedication instead of a Menaion day.
  const legacy = Array.from(fields.jurisdiction.options, option => readCookie("liturgy_" + option.value)?.temple);
  if (legacy.some(id => id && id !== "calendar")) {
    try {
      const response = await fetch("/temples", {signal: AbortSignal.timeout(5000)});
      if (response.ok) {
        for (const temple of await response.json()) legacyDates.set(temple.id, temple.date);
      }
    } catch {
      // The calendar is usable offline even when a legacy date cannot be resolved.
    }
  }
  restore();
  form.addEventListener("change", event => {
    if (event.target === fields.jurisdiction) restore();
    if (event.target === fields.feastStyle) {
      fields.feastDate.value = convertDate(fields.feastDate.valueAsDate, fields.feastStyle.value);
    }
    if (event.target === fields.styleDate) fields.date.value = convertDate(fields.date.valueAsDate, fields.styleDate.value);
    refresh();
    save();
  });
  form.onsubmit = event => {
    event.preventDefault();
    save();
    render();
    document.querySelector("#reading").scrollIntoView();
  };
  form.querySelector("button").disabled = false;
  if (form.checkValidity()) render();
}
start();
