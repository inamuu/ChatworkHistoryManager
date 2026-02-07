package export

import (
	"html"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
	"github.com/inamuu/ChatworkHistoryManager/internal/storage"
)

func WriteRoomHTML(outDir string, roomID int, msgs []chatwork.Message) error {
	p := storage.RoomIndexHTMLPath(outDir, roomID)
	tmp := p + ".tmp"

	// Group messages by local date (YYYY-MM-DD).
	byDay := map[string][]chatwork.Message{}
	for _, m := range msgs {
		day := time.Unix(m.SendTime, 0).Local().Format("2006-01-02")
		byDay[day] = append(byDay[day], m)
	}

	days := make([]string, 0, len(byDay))
	for d := range byDay {
		days = append(days, d)
	}
	sort.Strings(days)

	lastDay := ""
	if len(days) > 0 {
		lastDay = days[len(days)-1]
	}

	var sb strings.Builder
	sb.WriteString(`<!doctype html>
<html lang="ja">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Chatwork Backup: room ` + itoa(roomID) + `</title>
  <style>
    :root { --bg:#0b0f14; --fg:#e6edf3; --muted:#9aa4af; --line:#243041; --accent:#7dd3fc; }
    html,body{ height:100%; }
    body{ margin:0; background:radial-gradient(1200px 600px at 20% 0%, #10213b, transparent), var(--bg); color:var(--fg); font:16px/1.55 ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace; }
    header{ position:sticky; top:0; backdrop-filter: blur(10px); background:rgba(11,15,20,.72); border-bottom:1px solid var(--line); padding:14px 16px; z-index:10; }
    header .sub{ color:var(--muted); font-size:12px; margin-top:4px; }
    main{ max-width:980px; margin:0 auto; padding:18px 16px 64px; }

    .toolbar{ display:flex; flex-wrap:wrap; gap:10px; align-items:center; margin-top:10px; }
    .toolbar input[type="search"]{ flex:1 1 360px; min-width:240px; border:1px solid var(--line); border-radius:12px; padding:10px 12px; background:rgba(17,24,38,.85); color:var(--fg); outline:none; }
    .toolbar input[type="search"]::placeholder{ color:#7b8794; }
    .toolbar button{ border:1px solid var(--line); border-radius:12px; padding:10px 12px; background:rgba(17,24,38,.6); color:var(--fg); cursor:pointer; }
    .toolbar button:hover{ background:rgba(17,24,38,.82); }
    .toolbar .stat{ color:var(--muted); font-size:12px; }

    details.day{ border:1px solid var(--line); background:linear-gradient(180deg, rgba(17,24,38,.75), rgba(17,24,38,.45)); border-radius:14px; margin:12px 0; overflow:hidden; }
    details.day > summary{ list-style:none; cursor:pointer; padding:12px 12px; display:flex; gap:10px; align-items:baseline; }
    details.day > summary::-webkit-details-marker{ display:none; }
    .daytitle{ font-weight:800; }
    .daycount{ color:var(--muted); font-size:12px; }
    .daybody{ padding:0 12px 12px; }

    .msg{ border:1px solid var(--line); background:linear-gradient(180deg, rgba(17,24,38,.9), rgba(17,24,38,.72)); border-radius:14px; padding:12px 12px; margin:12px 0; box-shadow: 0 10px 30px rgba(0,0,0,.22); }
    .meta{ display:flex; flex-wrap:wrap; gap:10px; align-items:baseline; margin-bottom:8px; color:var(--muted); font-size:12px; }
    .meta a{ color:var(--accent); text-decoration:none; }
    .meta a:hover{ text-decoration:underline; }
    .author{ color:var(--fg); font-weight:700; }
    pre{ margin:0; white-space:pre-wrap; word-break:break-word; }
    .hidden{ display:none !important; }
  </style>
</head>
<body>
  <header>
    <div>Chatwork Backup: room ` + itoa(roomID) + `</div>
    <div class="sub">Generated at ` + html.EscapeString(time.Now().Format(time.RFC3339)) + `</div>
    <div class="toolbar">
      <input id="q" type="search" placeholder="検索: 本文 / 送信者 / message_id / 時刻" autocomplete="off" spellcheck="false">
      <button id="expand" type="button">全て開く</button>
      <button id="collapse" type="button">全て閉じる</button>
      <button id="clear" type="button">クリア</button>
      <span class="stat" id="stat"></span>
    </div>
  </header>
  <main>
`)

	for _, day := range days {
		openAttr := ""
		if day == lastDay {
			openAttr = " open"
		}
		dms := byDay[day]
		sb.WriteString(`    <details class="day" data-day="` + html.EscapeString(day) + `"` + openAttr + `>
      <summary>
        <span class="daytitle">` + html.EscapeString(day) + `</span>
        <span class="daycount">(` + itoa(len(dms)) + `)</span>
      </summary>
      <div class="daybody">
`)

		for _, m := range dms {
			ts := time.Unix(m.SendTime, 0).Local().Format(time.RFC3339)
			author := m.Account.Name
			if author == "" {
				author = "account"
			}
			idEsc := html.EscapeString(m.MessageID)
			sb.WriteString(`        <section class="msg" id="m-` + idEsc + `" data-author="` + html.EscapeString(author) + `" data-id="` + idEsc + `" data-ts="` + html.EscapeString(ts) + `">
          <div class="meta">
            <span class="author">` + html.EscapeString(author) + `</span>
            <span>` + html.EscapeString(ts) + `</span>
            <a href="#m-` + idEsc + `">#` + idEsc + `</a>
          </div>
          <pre>` + html.EscapeString(m.Body) + `</pre>
        </section>
`)
		}

		sb.WriteString(`      </div>
    </details>
`)
	}

	sb.WriteString(`  </main>
  <script>
    (function(){
      const q = document.getElementById('q');
      const dayEls = Array.from(document.querySelectorAll('details.day'));
      const msgEls = Array.from(document.querySelectorAll('section.msg'));
      const stat = document.getElementById('stat');
      const btnExpand = document.getElementById('expand');
      const btnCollapse = document.getElementById('collapse');
      const btnClear = document.getElementById('clear');

      function normalize(s){
        return (s || '').toLowerCase();
      }

      // Cache the searchable text per message. (innerText is expensive)
      const cache = new Map();
      function msgText(el){
        const a = el.getAttribute('data-author') || '';
        const id = el.getAttribute('data-id') || '';
        const ts = el.getAttribute('data-ts') || '';
        const body = el.innerText || '';
        return normalize(a + ' ' + id + ' ' + ts + ' ' + body);
      }
      function matches(el, needle){
        if (!needle) return true;
        let t = cache.get(el);
        if (!t){
          t = msgText(el);
          cache.set(el, t);
        }
        return t.indexOf(needle) !== -1;
      }

      function applyFilter(){
        const needle = normalize(q.value.trim());
        let visible = 0;

        for (const el of msgEls){
          const ok = matches(el, needle);
          el.classList.toggle('hidden', !ok);
          if (ok) visible++;
        }

        for (const d of dayEls){
          const hasVisible = d.querySelector('section.msg:not(.hidden)') !== null;
          d.classList.toggle('hidden', !hasVisible);
          if (needle && hasVisible) d.open = true;
        }

        stat.textContent = needle ? ('検索結果: ' + visible + '/' + msgEls.length + ' 件') : (visible + '/' + msgEls.length + ' 件');
      }

      q.addEventListener('input', applyFilter);
      btnExpand.addEventListener('click', function(){ for (const d of dayEls) d.open = true; });
      btnCollapse.addEventListener('click', function(){ for (const d of dayEls) d.open = false; });
      btnClear.addEventListener('click', function(){ q.value = ''; applyFilter(); q.focus(); });

      applyFilter();
    })();
  </script>
</body>
</html>
`)

	if err := os.WriteFile(tmp, []byte(sb.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func itoa(i int) string {
	// local small helper to avoid pulling strconv into this file.
	if i == 0 {
		return "0"
	}
	var b [32]byte
	n := len(b)
	x := i
	if x < 0 {
		x = -x
	}
	for x > 0 {
		n--
		b[n] = byte('0' + (x % 10))
		x /= 10
	}
	if i < 0 {
		n--
		b[n] = '-'
	}
	return string(b[n:])
}
