const $ = (selector) => document.querySelector(selector);
const en = document.documentElement.lang === "en";
function menu(open) {
  $("#nav").classList.toggle("open", open);
  $("#menu").setAttribute("aria-expanded", open);
}
$("#menu").onclick = () => menu(!$("#nav").classList.contains("open"));
$("#nav").onclick = () => menu(false);
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") menu(false);
});
if ($("#version"))
  $("#version").onchange = (e) => location.assign(e.target.value);

async function detectClient() {
  let platform = "";
  let arch = "";
  const uad = navigator.userAgentData;
  const ua = (navigator.userAgent || "").toLowerCase();
  const navPlatform = (navigator.platform || "").toLowerCase();
  if (
    uad?.mobile ||
    ua.includes("android") ||
    ua.includes("iphone") ||
    ua.includes("ipad") ||
    ua.includes("ipod") ||
    (navPlatform.includes("mac") && navigator.maxTouchPoints > 1)
  ) {
    return { platform: "", arch: "" };
  }
  if (uad) {
    const p = (uad.platform || "").toLowerCase();
    if (p.includes("win")) platform = "windows";
    else if (p.includes("mac")) platform = "macos";
    else if (p.includes("linux")) platform = "linux";
    if (typeof uad.getHighEntropyValues === "function") {
      try {
        const hi = await uad.getHighEntropyValues(["architecture", "bitness"]);
        const a = (hi.architecture || "").toLowerCase();
        const bits = String(hi.bitness || "");
        if (bits === "64") {
          if (a === "arm") arch = "arm64";
          else if (a === "x86") arch = "x86_64";
        }
      } catch {}
    }
  }
  if (!platform) {
    if (ua.includes("windows") || navPlatform.includes("win"))
      platform = "windows";
    else if (ua.includes("mac os") || navPlatform.includes("mac"))
      platform = "macos";
    else if (ua.includes("linux") || navPlatform.includes("linux"))
      platform = "linux";
  }
  if (!arch) {
    if (
      ua.includes("arm64") ||
      ua.includes("aarch64") ||
      navPlatform.includes("arm64") ||
      navPlatform.includes("aarch64")
    ) {
      arch = "arm64";
    } else if (
      ua.includes("x86_64") ||
      ua.includes("x64") ||
      ua.includes("win64") ||
      ua.includes("wow64") ||
      ua.includes("amd64") ||
      navPlatform.includes("x86_64") ||
      navPlatform.includes("amd64")
    ) {
      arch = "x86_64";
    }
  }
  return { platform, arch };
}

const packages = Array.from(
  document.querySelectorAll(".package[data-asset-id]"),
);
if (packages.length) {
  detectClient().then(({ platform, arch }) => {
    if (!platform || !arch) return;
    let matches = [];
    if (platform === "windows" || platform === "macos") {
      matches = packages.filter(
        (el) => el.dataset.platform === platform && el.dataset.arch === arch,
      );
    } else if (platform === "linux") {
      matches = packages.filter(
        (el) => el.dataset.platform === "appimage" && el.dataset.arch === arch,
      );
    }
    for (const el of matches) {
      el.classList.add("recommended");
      const head = el.querySelector(".pkg-head");
      if (head && !head.querySelector(".tag.rec")) {
        const badge = document.createElement("span");
        badge.className = "tag rec";
        badge.textContent = en ? "Recommended" : "推荐";
        head.append(badge);
      }
    }
  });

  fetch("/api/v1/stats/downloads")
    .then((res) => (res.ok ? res.json() : null))
    .then((stats) => {
      if (!stats) return;
      const fmt = new Intl.NumberFormat(en ? "en-US" : "zh-CN");
      const totalEl = $("#dl-total");
      if (totalEl && Number(stats.total) > 0) {
        totalEl.textContent = en
          ? "All versions: " + fmt.format(stats.total) + " downloads"
          : "全版本累计下载 " + fmt.format(stats.total) + " 次";
        totalEl.hidden = false;
      }
      if (!Array.isArray(stats.per_asset)) return;
      const counts = new Map();
      for (const item of stats.per_asset) {
        if (item && item.asset_id && Number(item.count) > 0) {
          counts.set(item.asset_id, Number(item.count));
        }
      }
      for (const el of packages) {
        const n = counts.get(el.dataset.assetId);
        if (!n) continue;
        const countEl = el.querySelector(".pkg-count");
        if (countEl) {
          countEl.textContent = en
            ? fmt.format(n) + (n === 1 ? " download" : " downloads")
            : fmt.format(n) + " 次下载";
          countEl.hidden = false;
        }
      }
    })
    .catch(() => {});
}

if ($("#editor")) {
  const frame = $("#frame");
  const shots = document.querySelectorAll("[data-shot]");
  const controls = document.querySelectorAll(".adjust input");
  let position = 0,
    last,
    timer = null,
    playing = false;
  const pad = (n) => String(Math.floor(n)).padStart(2, "0");
  function draw() {
    const index = Math.floor(position / 4);
    frame.className = "shot s" + index;
    shots.forEach((b) =>
      b.classList.toggle("active", Number(b.dataset.shot) === index),
    );
    $(".controls time").textContent =
      "00:00:" + pad(position) + ":" + pad((position % 1) * 24);
    $("#cursor").style.left = (position / 16) * 100 + "%";
  }
  function seek(index) {
    position = ((index + 4) % 4) * 4;
    draw();
  }
  function setPlaying(next) {
    playing = next;
    if (playing) {
      last = performance.now();
      if (!timer) {
        timer = setInterval(() => {
          const now = performance.now();
          position = (position + (now - last) / 1000) % 16;
          last = now;
          draw();
        }, 1000 / 24);
      }
    } else if (timer) {
      clearInterval(timer);
      timer = null;
    }
    $("#play use").setAttribute(
      "href",
      "/static/icons.svg#" + (playing ? "pause" : "play"),
    );
    $("#play").setAttribute("aria-label", playing ? "Pause" : "Play");
  }
  shots.forEach((b) => (b.onclick = () => seek(Number(b.dataset.shot))));
  $("#next").onclick = () => seek(Math.floor(position / 4) + 1);
  $("#prev").onclick = () => seek(Math.floor(position / 4) - 1);
  $("#play").onclick = () => setPlaying(!playing);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden && playing) setPlaying(false);
  });
  if (document.fullscreenEnabled) {
    $("#full").onclick = () =>
      document.fullscreenElement
        ? document.exitFullscreen()
        : $(".viewer").requestFullscreen();
  } else $("#full").hidden = true;
  controls.forEach(
    (input) =>
      (input.oninput = () => {
        input.nextElementSibling.value = input.value;
        const [light, contrast, sat] = Array.from(
          controls,
          (el) => 100 + Number(el.value),
        );
        $(".screen").style.filter =
          "brightness(" +
          light +
          "%) contrast(" +
          contrast +
          "%) saturate(" +
          sat +
          "%)";
      }),
  );
  for (let i = 0; i < 520; i++) {
    const line = document.createElement("i");
    line.style.height =
      6 + Math.abs(Math.sin(i / 15) * Math.cos(i * 12.7) * 87) + "%";
    $(".wave").append(line);
  }
  draw();
}

const form = $("form");
if (form)
  form.onsubmit = async (event) => {
    event.preventDefault();
    const output = $("form output, .results");
    const submitter = event.submitter;
    const action = submitter?.value;
    const data = new FormData(form);
    const report = form.id === "report";
    let url = report ? "/api/v1/bug-reports" : "/api/admin/bug-reports";
    if (action)
      url = "/api/admin/releases/sync" + (action === "status" ? "/status" : "");
    output.textContent = "…";
    if (submitter) submitter.disabled = true;
    try {
      const res = await fetch(
        url,
        report
          ? { method: "POST", body: data }
          : {
              method: action === "sync" ? "POST" : "GET",
              headers: {
                Authorization: "Bearer " + ($("#admin-token")?.value || ""),
              },
            },
      );
      if (!res.ok) throw new Error(await res.text());
      const result = await res.json();
      if (report) {
        form.reset();
        output.textContent =
          (en ? "Report received · " : "反馈已收到 · ") + result.id;
      } else if (result.reports) {
        output.replaceChildren();
        if (!result.reports.length) output.textContent = "No reports";
        for (const report of result.reports) {
          const item = document.createElement("details");
          const summary = document.createElement("summary");
          summary.textContent = report.title + " · " + report.app_version;
          item.append(
            summary,
            [report.created_at, report.email, report.content]
              .filter(Boolean)
              .join("\n"),
          );
          for (const kind of ["screenshot", "log"]) {
            if (!report[kind + "_url"]) continue;
            const link = document.createElement("a");
            link.href = report[kind + "_url"];
            link.textContent = "↓ " + report[kind + "_filename"];
            item.append("\n", link);
          }
          output.append(item);
        }
      } else
        output.textContent =
          result.message ||
          (result.running ? "Syncing…" : result.last_result || "Idle");
    } catch (error) {
      output.textContent = error.message;
    } finally {
      if (submitter) submitter.disabled = false;
    }
  };
