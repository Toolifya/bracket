/* bracket docs — navigation, theme, search, copy, highlighting. No deps. */
(function () {
  "use strict";

  var root = document.documentElement;
  var body = document.body;

  /* ---------------- theme ---------------- */

  var THEME_KEY = "bracket-docs-theme";
  var themeBtn = document.getElementById("themeBtn");

  function readTheme() {
    try {
      var stored = localStorage.getItem(THEME_KEY);
      if (stored === "light" || stored === "dark") return stored;
    } catch (_) {
      /* storage may be unavailable */
    }
    return window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";
  }

  function applyTheme(theme) {
    root.dataset.theme = theme;
    if (themeBtn) {
      themeBtn.textContent = theme === "dark" ? "☀" : "☾";
      themeBtn.setAttribute(
        "aria-label",
        theme === "dark" ? "Açık temaya geç" : "Koyu temaya geç"
      );
      themeBtn.title = theme === "dark" ? "Açık tema" : "Koyu tema";
    }
    try {
      localStorage.setItem(THEME_KEY, theme);
    } catch (_) {
      /* ignore */
    }
  }

  applyTheme(readTheme());

  if (themeBtn) {
    themeBtn.addEventListener("click", function () {
      applyTheme(root.dataset.theme === "dark" ? "light" : "dark");
    });
  }

  /* ---------------- language selector ---------------- */

  var langSelect = document.getElementById("langSelect");
  if (langSelect) {
    langSelect.addEventListener("change", function () {
      if (langSelect.value) window.location.href = langSelect.value;
    });
  }

  /* ---------------- mobile navigation ---------------- */

  var menuBtn = document.getElementById("menuBtn");
  var scrim = document.getElementById("scrim");
  var navLinks = Array.prototype.slice.call(
    document.querySelectorAll("#nav a[data-nav]")
  );

  function setNav(open) {
    body.classList.toggle("nav-open", open);
    if (menuBtn) menuBtn.setAttribute("aria-expanded", open ? "true" : "false");
  }

  if (menuBtn) {
    menuBtn.addEventListener("click", function () {
      setNav(!body.classList.contains("nav-open"));
    });
  }
  if (scrim) scrim.addEventListener("click", function () { setNav(false); });

  navLinks.forEach(function (link) {
    link.addEventListener("click", function () { setNav(false); });
  });

  /* ---------------- search ---------------- */

  var search = document.getElementById("search");
  var nav = document.getElementById("nav");
  var noResults = document.getElementById("noResults");

  function filterNav(query) {
    if (!nav) return 0;
    var q = query.trim().toLowerCase();
    var visible = 0;

    navLinks.forEach(function (link) {
      var match = !q || link.textContent.toLowerCase().indexOf(q) !== -1;
      link.classList.toggle("is-hidden", !match);
      if (match) visible++;
    });

    var groups = Array.prototype.slice.call(nav.querySelectorAll(".nav-group"));
    groups.forEach(function (group) {
      var el = group.nextElementSibling;
      var any = false;
      while (el && !el.classList.contains("nav-group")) {
        if (el.matches && el.matches("a[data-nav]") && !el.classList.contains("is-hidden")) {
          any = true;
        }
        el = el.nextElementSibling;
      }
      group.classList.toggle("is-hidden", !any);
    });

    if (noResults) noResults.classList.toggle("show", visible === 0);
    return visible;
  }

  if (search) {
    search.addEventListener("input", function () {
      filterNav(search.value);
    });

    search.addEventListener("keydown", function (event) {
      if (event.key === "Enter") {
        var first = navLinks.filter(function (link) {
          return !link.classList.contains("is-hidden");
        })[0];
        if (first) {
          first.click();
          search.blur();
        }
      } else if (event.key === "Escape") {
        search.value = "";
        filterNav("");
        search.blur();
      }
    });
  }

  /* ---------------- highlight + copy ---------------- */

  var GO_KEYWORDS = new Set(
    (
      "package import func return if else for range var const type struct interface " +
      "map chan go defer select switch case default break continue fallthrough nil " +
      "true false make new string int int8 int16 int32 int64 uint uint8 uint16 uint32 " +
      "uint64 uintptr byte rune bool error any float32 float64 true"
    ).split(" ")
  );

  var BASH_KEYWORDS = new Set(
    "go run test build vet generate curl git cd echo export set make npm docker".split(" ")
  );

  function escapeHtml(source) {
    return source
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
  }

  function highlightGo(source) {
    var re =
      /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|(`[^`]*`|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|\b(\d+(?:\.\d+)?)\b|([A-Za-z_][A-Za-z0-9_]*)/g;
    var out = "";
    var last = 0;
    var match;
    while ((match = re.exec(source))) {
      out += escapeHtml(source.slice(last, match.index));
      if (match[1]) {
        out += '<span class="tok-com">' + escapeHtml(match[1]) + "</span>";
      } else if (match[2]) {
        out += '<span class="tok-str">' + escapeHtml(match[2]) + "</span>";
      } else if (match[3]) {
        out += '<span class="tok-num">' + escapeHtml(match[3]) + "</span>";
      } else if (match[4]) {
        var word = match[4];
        var cls = GO_KEYWORDS.has(word)
          ? "tok-kw"
          : /^[A-Z]/.test(word)
          ? "tok-type"
          : "";
        out += cls
          ? '<span class="' + cls + '">' + escapeHtml(word) + "</span>"
          : escapeHtml(word);
      }
      last = re.lastIndex;
    }
    return out + escapeHtml(source.slice(last));
  }

  function highlightBash(source) {
    var re =
      /(#[^\n]*)|(`[^`]*`|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|\b(\d+(?:\.\d+)?)\b|([A-Za-z_][A-Za-z0-9_-]*)/g;
    var out = "";
    var last = 0;
    var match;
    while ((match = re.exec(source))) {
      out += escapeHtml(source.slice(last, match.index));
      if (match[1]) {
        out += '<span class="tok-com">' + escapeHtml(match[1]) + "</span>";
      } else if (match[2]) {
        out += '<span class="tok-str">' + escapeHtml(match[2]) + "</span>";
      } else if (match[3]) {
        out += '<span class="tok-num">' + escapeHtml(match[3]) + "</span>";
      } else if (match[4]) {
        var word = match[4];
        out += BASH_KEYWORDS.has(word)
          ? '<span class="tok-kw">' + escapeHtml(word) + "</span>"
          : escapeHtml(word);
      }
      last = re.lastIndex;
    }
    return out + escapeHtml(source.slice(last));
  }

  function highlightGeneric(source) {
    var re = /("(?:\\.|[^"\\])*")|\b(-?\d+(?:\.\d+)?)\b|\b(true|false|null)\b/g;
    var out = "";
    var last = 0;
    var match;
    while ((match = re.exec(source))) {
      out += escapeHtml(source.slice(last, match.index));
      if (match[1]) {
        out += '<span class="tok-str">' + escapeHtml(match[1]) + "</span>";
      } else if (match[2]) {
        out += '<span class="tok-num">' + escapeHtml(match[2]) + "</span>";
      } else if (match[3]) {
        out += '<span class="tok-kw">' + escapeHtml(match[3]) + "</span>";
      }
      last = re.lastIndex;
    }
    return out + escapeHtml(source.slice(last));
  }

  function highlight(source, lang) {
    if (lang === "go") return highlightGo(source);
    if (lang === "bash" || lang === "sh" || lang === "shell") return highlightBash(source);
    if (lang === "json") return highlightGeneric(source);
    return null;
  }

  var LANG_LABELS = {
    go: "Go",
    bash: "Terminal",
    sh: "Terminal",
    shell: "Terminal",
    json: "JSON",
    html: "HTML",
    css: "CSS",
    js: "JavaScript",
    javascript: "JavaScript"
  };

  function copyText(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(text).then(
        function () { return true; },
        function () { return legacyCopy(text); }
      );
    }
    return Promise.resolve(legacyCopy(text));
  }

  function legacyCopy(text) {
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.top = "-1000px";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    var ok = false;
    try {
      ok = document.execCommand("copy");
    } catch (_) {
      ok = false;
    }
    area.remove();
    return ok;
  }

  var blocks = Array.prototype.slice.call(document.querySelectorAll(".code"));

  blocks.forEach(function (block) {
    var code = block.querySelector("pre > code");
    if (!code) return;

    var langMatch = code.className.match(/language-([\w-]+)/);
    var lang = langMatch ? langMatch[1].toLowerCase() : "";

    if (lang) {
      var highlighted = highlight(code.textContent, lang);
      if (highlighted !== null) code.innerHTML = highlighted;
    }

    var head = document.createElement("div");
    head.className = "code-head";

    var label = document.createElement("span");
    label.className = "code-lang";
    label.textContent = LANG_LABELS[lang] || "Kod";

    var button = document.createElement("button");
    button.type = "button";
    button.className = "copy-btn";
    button.textContent = "Kopyala";
    button.addEventListener("click", function () {
      copyText(code.textContent).then(function (ok) {
        if (!ok) return;
        button.textContent = "Kopyalandı ✓";
        button.classList.add("copied");
        window.setTimeout(function () {
          button.textContent = "Kopyala";
          button.classList.remove("copied");
        }, 1600);
      });
    });

    head.appendChild(label);
    head.appendChild(button);
    block.insertBefore(head, block.firstChild);
  });

  /* ---------------- scrollspy + progress + to top ---------------- */

  var progress = document.getElementById("progress");
  var toTop = document.getElementById("toTop");
  var sections = [];

  navLinks.forEach(function (link) {
    var href = link.getAttribute("href");
    if (!href || href.charAt(0) !== "#") return;
    var section = document.getElementById(href.slice(1));
    if (section) sections.push({ link: link, section: section });
  });

  var ticking = false;

  function updateScrollUI() {
    ticking = false;

    var scrollY = window.scrollY || window.pageYOffset;

    if (toTop) toTop.classList.toggle("show", scrollY > 600);

    if (progress) {
      var max = document.documentElement.scrollHeight - window.innerHeight;
      progress.style.width = (max > 0 ? (scrollY / max) * 100 : 0) + "%";
    }

    if (!sections.length) return;

    var offset = 120;
    var current = sections[0];
    for (var i = 0; i < sections.length; i++) {
      if (sections[i].section.offsetTop - offset <= scrollY) current = sections[i];
    }

    var atBottom =
      window.innerHeight + scrollY >= document.documentElement.scrollHeight - 4;
    if (atBottom) current = sections[sections.length - 1];

    sections.forEach(function (item) {
      item.link.classList.toggle("active", item === current);
    });
  }

  function onScroll() {
    if (ticking) return;
    ticking = true;
    window.requestAnimationFrame(updateScrollUI);
  }

  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", onScroll);
  updateScrollUI();

  if (toTop) {
    toTop.addEventListener("click", function () {
      window.scrollTo({ top: 0, behavior: "smooth" });
    });
  }

  /* ---------------- keyboard shortcuts ---------------- */

  document.addEventListener("keydown", function (event) {
    var tag = (event.target && event.target.tagName) || "";
    var typing = tag === "INPUT" || tag === "TEXTAREA" || event.target.isContentEditable;

    if (event.key === "/" && !typing) {
      event.preventDefault();
      if (search) search.focus();
    } else if (event.key === "Escape" && body.classList.contains("nav-open")) {
      setNav(false);
    }
  });
})();
