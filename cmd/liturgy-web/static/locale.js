"use strict";

// Russian is the source language of the static form. Keep option values
// and cookie keys independent of the displayed labels.
const uiLocale = (navigator.languages?.length ? navigator.languages : [navigator.language])
  .map(tag => tag.toLowerCase().split("-")[0])
  .find(lang => ["ru", "en", "de"].includes(lang)) || "en";

const messages = new Map([
  ["Суточный круг · Богослужения", "Daily cycle · Services", "Tageskreis · Gottesdienste"],
  ["☦ Суточный круг", "☦ Daily cycle", "☦ Tageskreis"],
  ["Связаться с проектом ↗", "Contact the project ↗", "Kontakt zum Projekt ↗"],
  ["Богослужение", "Worship", "Gottesdienst"],
  ["Дата", "Date", "Datum"],
  ["Календарь", "Calendar", "Kalender"],
  ["Новый стиль", "New Style", "Neuer Stil"],
  ["Старый стиль", "Old Style", "Alter Stil"],
  ["Служба", "Service", "Gottesdienst auswählen"],
  ["Весь суточный круг", "Full daily cycle", "Gesamter Tageskreis"],
  ["Вечерня", "Vespers", "Vesper"],
  ["Повечерие", "Compline", "Komplet"],
  ["Полунощница", "Midnight Office", "Mitternachtsgottesdienst"],
  ["Утреня", "Matins", "Orthros"],
  ["Первый час", "First Hour", "Erste Stunde"],
  ["Третий час", "Third Hour", "Dritte Stunde"],
  ["Шестой час", "Sixth Hour", "Sechste Stunde"],
  ["Девятый час", "Ninth Hour", "Neunte Stunde"],
  ["Изобразительны", "Typika", "Typika"],
  ["Литургия", "Divine Liturgy", "Göttliche Liturgie"],
  ["Приход", "Parish", "Gemeinde"],
  ["Юрисдикция", "Jurisdiction", "Jurisdiktion"],
  ["РПЦ", "Russian Orthodox Church", "Russisch-Orthodoxe Kirche"],
  ["РПЦЗ", "Russian Orthodox Church Outside Russia", "Russisch-Orthodoxe Kirche im Ausland"],
  ["Православная церковь в Америке", "Orthodox Church in America", "Orthodoxe Kirche in Amerika"],
  ["Другая", "Other", "Andere"],
  ["Для каждой юрисдикции сохраняются свои настройки. Устав рендерера общий.", "Settings are saved separately for each jurisdiction. All use the same liturgical rules.", "Die Einstellungen werden je Jurisdiktion gespeichert. Für alle gilt dieselbe Gottesdienstordnung."],
  ["Престольный праздник", "Patronal feast", "Patronatsfest"],
  ["Календарь праздника", "Feast calendar", "Kalender des Patronatsfests"],
  ["Для Минеи используются день и месяц по старому стилю.", "The Menaion uses the Old Style day and month.", "Das Menäon verwendet Tag und Monat nach altem Stil."],
  ["Вторая служба дня", "Second service of the day", "Zweiter Gottesdienst des Tages"],
  ["С диаконом", "With a deacon", "Mit Diakon"],
  ["Мирским чином", "Reader’s service", "Laiendienst"],
  ["По Типикону", "Follow the Typikon", "Nach dem Typikon"],
  ["Лития по выбору настоятеля", "Litiya where optional", "Litija, wo freigestellt"],
  ["Отдельно", "Standalone", "Einzeln"],
  ["Текст", "Text", "Text"],
  ["Язык", "Language", "Sprache"],
  ["Второй язык", "Second language", "Zweitsprache"],
  ["Без перевода", "No translation", "Ohne Übersetzung"],
  ["Церковнославянский", "Church Slavonic", "Kirchenslawisch"],
  ["Гражданский шрифт", "Civil script", "Zivilschrift"],
  ["Вид", "View", "Ansicht"],
  ["Для молящихся", "Congregation", "Gemeinde"],
  ["Для клироса", "Choir", "Chor"],
  ["Семинарист", "Seminarian", "Seminarist"],
  ["Стихи псалмов", "Psalm verses", "Psalmverse"],
  ["Кратко", "Short", "Kurz"],
  ["Петь", "Sing", "Singen"],
  ["Читать", "Read", "Lesen"],
  ["Шрифт", "Font", "Schriftart"],
  ["Из службы", "Service default", "Standard des Gottesdienstes"],
  ["Hirmos, Irmologion и Knijitsa загружаются с сайта. Остальные шрифты требуют установки.", "Hirmos, Irmologion and Knijitsa load from this site. Other fonts require local installation.", "Hirmos, Irmologion und Knijitsa werden von dieser Website geladen. Andere Schriften müssen lokal installiert sein."],
  ["Показать службу", "Show service", "Gottesdienst anzeigen"],
  ["Показать весь круг", "Show full cycle", "Tageskreis anzeigen"],
  ["Настройки хранятся в cookies этого браузера в течение года. Дата не сохраняется.", "This browser stores your settings in cookies for one year. The date is not saved.", "Dieser Browser speichert Ihre Einstellungen ein Jahr lang in Cookies. Das Datum wird nicht gespeichert."],
  ["Тексты служб", "Service texts", "Gottesdiensttexte"],
  ["ст. ст.", "O.S.", "a. St."],
  ["н. ст.", "N.S.", "n. St."],
].map(([ru, en, de]) => [ru, {en, de}]));

function translate(text) {
  return messages.get(text)?.[uiLocale] ?? text;
}

document.documentElement.lang = uiLocale;
document.title = translate(document.title);
const labels = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
while (labels.nextNode()) {
  const node = labels.currentNode;
  const text = node.data.trim();
  if (messages.has(text)) node.data = node.data.replace(text, translate(text));
}
for (const el of document.querySelectorAll("[aria-label]")) {
  el.setAttribute("aria-label", translate(el.getAttribute("aria-label")));
}
