// The deck4win player. One file plays in two windows: the display, for the
// audience, and the speaker view (S opens it), with the slide, the next
// slide, the notes and a timer. The windows tell each other where they are
// with postMessage (file:// pages cannot reach into each other otherwise),
// so moving in either one moves both: the display follows the speaker.
(function () {
  var SPEAKER = 'deck4win-speaker';
  var slides = document.querySelectorAll('.slide'), n = slides.length;
  var notes = JSON.parse(document.getElementById('notes-data').textContent);
  var counter = document.getElementById('counter'), cover = document.getElementById('cover');
  var speaker = window.name === SPEAKER;
  var peer = speaker ? window.opener : null; // the other window
  var cur = 0, blank = '', typed = '', timer, started = Date.now();

  if (speaker) {
    document.body.classList.add('speaker');
    // Slides sit at the top left of their boxes, not in the middle.
    for (var j = 0; j < n; j++) slides[j].setAttribute('preserveAspectRatio', 'xMinYMin meet');
  }

  function send() {
    if (peer && !peer.closed) peer.postMessage({ deck4win: true, slide: cur, blank: blank }, '*');
  }

  // show goes to slide i, with the screen blank ('black', 'white') or not.
  function show(i, b, quiet) {
    i = Math.max(0, Math.min(n - 1, i));
    var moved = i !== cur;
    slides[cur].classList.remove('on');
    if (cur + 1 < n) slides[cur + 1].classList.remove('next');
    cur = i;
    blank = b || '';
    slides[cur].classList.add('on');
    if (speaker && cur + 1 < n) slides[cur + 1].classList.add('next');
    document.body.classList.toggle('last', cur === n - 1);
    cover.style.display = blank ? 'block' : 'none';
    cover.style.background = blank;
    if (location.hash !== '#' + (cur + 1)) history.replaceState(null, '', '#' + (cur + 1));
    if (speaker) {
      document.getElementById('notes').textContent = notes[cur] || '';
      document.getElementById('notes').scrollTop = 0;
      var pos = document.getElementById('pos');
      pos.textContent = 'Slide ' + (cur + 1) + ' of ' + n;
      if (blank) {
        var tag = document.createElement('span');
        tag.className = 'blank';
        tag.textContent = blank + ' screen';
        pos.appendChild(tag);
      }
    } else if (!quiet && moved) {
      flash((cur + 1) + ' / ' + n, 1200);
    }
  }

  function flash(text, ms) {
    counter.textContent = text;
    counter.classList.add('on');
    clearTimeout(timer);
    timer = setTimeout(function () { counter.classList.remove('on'); }, ms);
  }

  function go(i, b) { show(i, b); send(); }

  function toggleBlank(c) { go(cur, blank === c ? '' : c); }

  function openSpeaker() {
    if (speaker) return;
    var w = window.open(location.href.split('#')[0] + '#' + (cur + 1), SPEAKER, 'width=1200,height=750');
    if (!w) { flash('The browser blocked the speaker window; allow pop-ups for this file.', 4000); return; }
    peer = w;
    w.focus();
  }

  window.addEventListener('message', function (e) {
    var m = e.data;
    if (!m || !m.deck4win) return;
    peer = e.source;
    if (m.hello) { send(); return; } // a speaker view that just opened takes our place
    show(m.slide, m.blank, true);
  });

  document.addEventListener('keydown', function (e) {
    if (e.ctrlKey || e.altKey || e.metaKey) return;
    var k = e.key;
    if (/^[0-9]$/.test(k)) { typed += k; return; }
    if (k === 'Enter' && typed) { go(parseInt(typed, 10) - 1); typed = ''; e.preventDefault(); return; }
    typed = '';
    switch (k) {
      case 'ArrowRight': case 'ArrowDown': case 'PageDown': case ' ': case 'Enter': case 'n': case 'N': go(cur + 1); break;
      case 'ArrowLeft': case 'ArrowUp': case 'PageUp': case 'Backspace': case 'p': case 'P': go(cur - 1); break;
      case 'Home': go(0); break;
      case 'End': go(n - 1); break;
      case 'b': case 'B': case '.': toggleBlank('black'); break;
      case 'w': case 'W': case ',': toggleBlank('white'); break;
      case 's': case 'S': openSpeaker(); break;
      case 'f': case 'F':
        if (document.fullscreenElement) document.exitFullscreen();
        else if (document.documentElement.requestFullscreen) document.documentElement.requestFullscreen();
        break;
      default: return;
    }
    e.preventDefault();
  });

  document.addEventListener('click', function (e) {
    if (e.target.closest('a, #bar, #notes') || String(window.getSelection())) return;
    if (speaker && e.target.closest('.slide.next')) { go(cur + 1); return; }
    if (speaker && !e.target.closest('.slide.on')) return;
    go(cur + (e.clientX < slides[cur].getBoundingClientRect().left + slides[cur].clientWidth / 4 ? -1 : 1));
  });

  var tx = null;
  document.addEventListener('touchstart', function (e) { tx = e.touches[0].clientX; }, { passive: true });
  document.addEventListener('touchend', function (e) {
    if (tx === null) return;
    var dx = e.changedTouches[0].clientX - tx;
    if (Math.abs(dx) > 40) go(cur + (dx < 0 ? 1 : -1));
    tx = null;
  });

  window.addEventListener('hashchange', function () {
    var i = parseInt(location.hash.slice(1), 10);
    if (!isNaN(i) && i - 1 !== cur) go(i - 1);
  });

  function two(v) { return (v < 10 ? '0' : '') + v; }
  function tick() {
    var s = Math.floor((Date.now() - started) / 1000), now = new Date();
    document.getElementById('timer').textContent = two(Math.floor(s / 3600)) + ':' + two(Math.floor(s / 60) % 60) + ':' + two(s % 60);
    document.getElementById('clock').textContent = two(now.getHours()) + ':' + two(now.getMinutes());
  }
  if (speaker) {
    document.getElementById('timer').addEventListener('click', function () { started = Date.now(); tick(); });
    setInterval(tick, 500);
    tick();
  }

  var start = parseInt(location.hash.slice(1), 10);
  show(isNaN(start) ? 0 : start - 1, '', true);
  if (speaker) {
    document.title = 'Speaker view: ' + document.title;
    if (peer) peer.postMessage({ deck4win: true, hello: true }, '*');
  } else {
    flash('S speaker view · F full screen', 3000);
  }
})();
