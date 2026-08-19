async function j(url, opts) {
  const r = await fetch(url, opts);
  const t = await r.text();
  let body;
  try { body = JSON.parse(t); } catch { body = t; }
  if (!r.ok) throw new Error(typeof body === "object" ? (body.error || JSON.stringify(body)) : t);
  return body;
}

async function refresh() {
  const views = await j("/api/subjects");
  const ul = document.getElementById("subjects");
  ul.innerHTML = "";
  for (const v of views) {
    const li = document.createElement("li");
    li.textContent = `${v.Name}  v${v.LatestVersion}  (${v.VersionCount})  ${v.Compatibility}`;
    ul.appendChild(li);
  }
  document.getElementById("stats").textContent = JSON.stringify(await j("/api/stats"), null, 2);
}

document.getElementById("refresh").onclick = () => refresh().catch(e => alert(e));

document.getElementById("reg-form").onsubmit = async (ev) => {
  ev.preventDefault();
  const fd = new FormData(ev.target);
  const body = {
    subject: fd.get("subject"),
    type: fd.get("type"),
    schema: fd.get("schema"),
  };
  try {
    const out = await j("/api/register", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    document.getElementById("reg-out").textContent = JSON.stringify(out, null, 2);
    await refresh();
  } catch (e) {
    document.getElementById("reg-out").textContent = String(e);
  }
};

document.getElementById("compat-form").onsubmit = async (ev) => {
  ev.preventDefault();
  const fd = new FormData(ev.target);
  const body = {
    subject: fd.get("subject"),
    type: fd.get("type"),
    schema: fd.get("schema"),
  };
  try {
    const out = await j("/api/compat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    document.getElementById("compat-out").textContent = JSON.stringify(out, null, 2);
  } catch (e) {
    document.getElementById("compat-out").textContent = String(e);
  }
};

refresh().catch(console.error);
