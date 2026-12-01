// Startseite des Handbuchs: weiter zur Sprache des Browsers. Eigene Datei statt Inline-Skript,
// weil die in FerrumCloud eingebaute Fassung (/help/) nur Skripte aus Dateien erlaubt.
(function () {
  var l = (navigator.languages && navigator.languages[0]) || navigator.language || 'en';
  location.replace((/^de\b/i.test(l) ? 'de' : 'en') + '/index.html');
})();
