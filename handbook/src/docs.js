// Handbuch: Verweis zurück in die App (nur eingebaut), Kapitelliste auf dem Handy, Bild groß (Lightbox) und Hervorhebung in "Auf dieser
// Seite" nach der Leseposition.
(function () {
  // In FerrumCloud eingebaut (/help/): Verweis zurück in die App zeigen; auf der Website nicht.
  if (location.pathname.indexOf('/help/') === 0) {
    document.querySelectorAll('.appback').forEach(function (a) { a.hidden = false; });
  }
  var lb = document.querySelector('.lightbox'), lbi = lb.querySelector('img');
  lb.addEventListener('click', function () { lb.classList.remove('show'); });
  document.querySelectorAll('article img').forEach(function (img) {
    img.addEventListener('click', function () { lbi.src = img.src; lbi.alt = img.alt; lb.classList.add('show'); });
  });
  var burger = document.querySelector('.burger');
  if (burger) burger.addEventListener('click', function () { document.body.classList.toggle('navopen'); });
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') { lb.classList.remove('show'); document.body.classList.remove('navopen'); }
  });
  document.querySelectorAll('.side a').forEach(function (a) {
    a.addEventListener('click', function () { document.body.classList.remove('navopen'); });
  });

  // Aktiver Abschnitt: die letzte Überschrift, die über der Lesekante liegt. So stimmen auch
  // kurze Abschnitte und das Ende der Seite.
  var links = Array.prototype.slice.call(document.querySelectorAll('.onpage a'));
  if (!links.length) return;
  var items = [];
  links.forEach(function (a) {
    var h = document.getElementById(decodeURIComponent(a.getAttribute('href').slice(1)));
    if (h) items.push({ a: a, h: h });
  });
  var current = null;
  function mark(item) {
    if (item === current) return;
    if (current) current.a.classList.remove('on');
    current = item;
    if (item) {
      item.a.classList.add('on');
      var box = item.a.closest('.onpage');
      var r = item.a.getBoundingClientRect(), b = box.getBoundingClientRect();
      if (r.top < b.top || r.bottom > b.bottom) item.a.scrollIntoView({ block: 'nearest' });
    }
  }
  function line() { return (parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 96) + 8; }
  var locked = null, lockTimer = 0;
  function update() {
    if (locked) { mark(locked); return; }
    var y = line(), pick = null;
    for (var i = 0; i < items.length; i++) {
      if (items[i].h.getBoundingClientRect().top <= y) pick = items[i]; else break;
    }
    if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2) {
      // Ganz unten erreichen die letzten Abschnitte die Lesekante nie.
      var vis = items.filter(function (it) { return it.h.getBoundingClientRect().top < window.innerHeight; });
      if (vis.length && (!pick || items.indexOf(vis[vis.length - 1]) > items.indexOf(pick))) pick = vis[vis.length - 1];
    }
    mark(pick);
  }
  var ticking = false;
  window.addEventListener('scroll', function () {
    if (!ticking) { ticking = true; requestAnimationFrame(function () { ticking = false; update(); }); }
  }, { passive: true });
  window.addEventListener('resize', update);
  // Ein Klick in der Liste markiert den Eintrag sofort und hält ihn, solange sanft gescrollt wird.
  items.forEach(function (it) {
    it.a.addEventListener('click', function () {
      locked = it; mark(it);
      clearTimeout(lockTimer);
      lockTimer = setTimeout(function () { locked = null; update(); }, 900);
    });
  });
  var touched = false;
  ['wheel', 'touchstart', 'keydown', 'mousedown'].forEach(function (ev) {
    window.addEventListener(ev, function () {
      touched = true;
      if (locked && ev !== 'mousedown') { locked = null; clearTimeout(lockTimer); }
    }, { passive: true });
  });
  // Mit #anker geöffnet: Schriften und Bilder können die Lage noch verschieben, also die
  // Überschrift nach dem Laden wieder an ihren Platz bringen, wenn der Leser nicht schon weiter ist.
  if (location.hash) {
    var target = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (target) window.addEventListener('load', function () {
      var off = target.getBoundingClientRect().top - (line() - 8);
      if (!touched && Math.abs(off) > 4) target.scrollIntoView({ behavior: 'auto' });
      update();
    });
  }
  update();
})();
