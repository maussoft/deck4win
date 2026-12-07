// The deck4win player. One file plays in two windows: the display, for the
// audience, and the speaker view (S opens it), with the slide, the next
// slide, the notes and a timer. The windows tell each other where they are
// with postMessage (file:// pages cannot reach into each other otherwise),
// so moving in either one moves both: the display follows the speaker.
// Slides come in with their transition, and the items of lists that build
// appear one step at a time.
(function () {
  var SPEAKER = 'deck4win-speaker';
  var slides = document.querySelectorAll('.slide'), n = slides.length;
  var notes = JSON.parse(document.getElementById('notes-data').textContent);
  var counter = document.getElementById('counter'), cover = document.getElementById('cover');
  var speaker = window.name === SPEAKER;
  var peer = speaker ? window.opener : null; // the other window
  var cur = 0, step = 0, blank = '', typed = '', timer, started = Date.now();
  var running = []; // the animations of a transition

  function steps(i) { return parseInt(slides[i].getAttribute('data-steps') || '0', 10); }

  // setStep shows the items of slide i up to build step k.
  function setStep(i, k) {
    var items = slides[i].querySelectorAll('[data-step]');
    for (var j = 0; j < items.length; j++) {
      items[j].classList.toggle('hide', parseInt(items[j].getAttribute('data-step'), 10) > k);
    }
  }

  // transition plays the transition from slide a to slide b; back plays
  // the one a came in with, in reverse.
  function transition(a, b, back) {
    running.forEach(function (x) { x.finish(); });
    running = [];
    var el = back ? slides[a] : slides[b];
    var kind = el.getAttribute('data-transition');
    if (speaker || !kind || !el.animate || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    var opts = { duration: parseFloat(el.getAttribute('data-duration') || '0.4') * 1000, easing: 'ease-in-out' };
    var from = slides[a], to = slides[b], d = back ? -1 : 1;
    from.classList.add('out');
    var frames = {
      fade: [{ opacity: 0 }, { opacity: 1 }],
      push: [{ transform: 'translateX(' + 100 * d + '%)' }, { transform: 'none' }],
      wipe: [{ clipPath: back ? 'inset(0 0 0 100%)' : 'inset(0 100% 0 0)' }, { clipPath: 'inset(0)' }],
      zoom: [{ opacity: 0, transform: 'scale(.8)' }, { opacity: 1, transform: 'none' }]
    }[kind];
    if (!frames) { from.classList.remove('out'); return; }
    var x = to.animate(frames, opts);
    running.push(x);
    if (kind === 'push') running.push(from.animate([{ transform: 'none' }, { transform: 'translateX(' + -100 * d + '%)' }], opts));
    x.onfinish = x.oncancel = function () { from.classList.remove('out'); };
  }

  if (speaker) {
    document.body.classList.add('speaker');
    // Slides sit at the top left of their boxes, not in the middle.
    for (var j = 0; j < n; j++) slides[j].setAttribute('preserveAspectRatio', 'xMinYMin meet');
  }

  function send() {
    if (peer && !peer.closed) peer.postMessage({ deck4win: true, slide: cur, step: step, blank: blank }, '*');
  }

  // show goes to build step k of slide i, with the screen blank ('black',
  // 'white') or not. The new slide comes in with its transition unless
  // still is true.
  function show(i, b, quiet, k, still) {
    i = Math.max(0, Math.min(n - 1, i));
    k = Math.max(0, Math.min(steps(i), k || 0));
    var moved = i !== cur;
    slides[cur].classList.remove('on');
    if (cur + 1 < n) slides[cur + 1].classList.remove('next');
    if (moved && !still) transition(cur, i, i < cur);
    cur = i;
    step = k;
    setStep(cur, step);
    if (speaker && cur + 1 < n) setStep(cur + 1, steps(cur + 1));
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
      pos.textContent = 'Slide ' + (cur + 1) + ' of ' + n + (steps(cur) ? ', step ' + step + ' of ' + steps(cur) : '');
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

  function go(i, b, k, still) { show(i, b, false, k, still); send(); }

  // next shows the next build step, or the next slide; prev takes a step
  // back, or goes to the previous slide with all of it shown.
  function next() { if (!blank && step < steps(cur)) go(cur, '', step + 1); else go(cur + 1); }
  function prev() { if (!blank && step > 0) go(cur, '', step - 1); else if (cur > 0) go(cur - 1, '', steps(cur - 1)); }

  function toggleBlank(c) { go(cur, blank === c ? '' : c, step); }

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
    show(m.slide, m.blank, true, m.step || 0);
  });

  document.addEventListener('keydown', function (e) {
    if (e.ctrlKey || e.altKey || e.metaKey) return;
    var k = e.key;
    if (/^[0-9]$/.test(k)) { typed += k; return; }
    if (k === 'Enter' && typed) { go(parseInt(typed, 10) - 1, '', 0, true); typed = ''; e.preventDefault(); return; }
    typed = '';
    switch (k) {
      case 'ArrowRight': case 'ArrowDown': case 'PageDown': case ' ': case 'Enter': case 'n': case 'N': next(); break;
      case 'ArrowLeft': case 'ArrowUp': case 'PageUp': case 'Backspace': case 'p': case 'P': prev(); break;
      case 'Home': go(0, '', 0, true); break;
      case 'End': go(n - 1, '', 0, true); break;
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
    if (e.clientX < slides[cur].getBoundingClientRect().left + slides[cur].clientWidth / 4) prev(); else next();
  });

  var tx = null;
  document.addEventListener('touchstart', function (e) { tx = e.touches[0].clientX; }, { passive: true });
  document.addEventListener('touchend', function (e) {
    if (tx === null) return;
    var dx = e.changedTouches[0].clientX - tx;
    if (Math.abs(dx) > 40) { if (dx < 0) next(); else prev(); }
    tx = null;
  });

  window.addEventListener('hashchange', function () {
    var i = parseInt(location.hash.slice(1), 10);
    if (!isNaN(i) && i - 1 !== cur) go(i - 1, '', 0, true);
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
  show(isNaN(start) ? 0 : start - 1, '', true, 0, true);
  if (speaker) {
    document.title = 'Speaker view: ' + document.title;
    if (peer) peer.postMessage({ deck4win: true, hello: true }, '*');
  } else {
    flash('S speaker view · F full screen', 3000);
  }
})();
