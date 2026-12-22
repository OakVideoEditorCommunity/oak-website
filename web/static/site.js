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
