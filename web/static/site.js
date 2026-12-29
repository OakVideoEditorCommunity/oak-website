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
const version = $("#version");
if (version) {
  // History navigation can restore a select value from a different release.
  const rendered = version.querySelector("option[selected]").value;
  version.onchange = () => {
    const target = version.value;
    version.value = rendered;
    location.assign(target);
  };
  window.addEventListener("pageshow", () => { version.value = rendered; });
}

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
  // Apple silicon browsers can also report MacIntel or an Intel user agent.
  if (!arch && platform !== "macos") {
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
      const releaseEl = $("#dl-release");
      if (releaseEl && stats.per_release) {
        const count = stats.per_release[releaseEl.dataset.releaseId] ?? 0;
        const tag = releaseEl.dataset.tag;
        releaseEl.textContent = en
          ? tag + ": " + fmt.format(count) + (count === 1 ? " download" : " downloads")
          : tag + " 累计下载 " + fmt.format(count) + " 次";
        releaseEl.hidden = false;
      }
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

const reportForm = $("#report");
if (reportForm) {
  const fields = reportForm.elements;
  const missing = en ? "Enter an email or another way to reach you." : "请填写电子邮箱或其他联系方式。";
  const hints = {
    version: en ? "Enter a version such as 0.6.2 or a commit hash." : "请填写版本号（如 0.6.2）或提交哈希。",
    email: en ? "Enter a valid email address." : "请填写有效的电子邮箱。",
    contact: en ? "Include the platform and account, e.g. Telegram: @username." : "请填写平台和账号，例如 QQ：12345678。",
    content: en ? "Describe the symptoms in at least 6 characters." : "请用至少 6 个字描述具体表现。",
    steps: en ? "Describe the steps in at least 5 characters." : "请用至少 5 个字描述复现步骤。",
  };
  const checkContact = () => {
    fields.email.setCustomValidity(!fields.email.value.trim() && !fields.contact.value.trim() ? missing : "");
    fields.contact.setCustomValidity("");
  };
  reportForm.addEventListener("input", ({target}) => {
    target.setCustomValidity("");
    if (target === fields.email || target === fields.contact) checkContact();
  });
  reportForm.onsubmit = async (event) => {
    event.preventDefault();
    const output = $("#report output");
    output.textContent = "";
    output.classList.remove("error");
    checkContact();
    if (!reportForm.reportValidity()) return;
    output.textContent = "…";
    const submit = $("#report button");
    submit.disabled = true;
    try {
      const response = await fetch("/api/v1/bug-reports", {
        method: "POST",
        body: new FormData(reportForm),
      });
      if (!response.ok) {
        const message = (await response.text()).trim();
        const name = message.startsWith("invalid ") ? message.slice(8) : "";
        const field = fields.namedItem(name);
        if (field) {
          output.textContent = "";
          field.setCustomValidity(hints[name] || (en ? "Check this field." : "请检查此项，不能只填写空格。"));
          field.reportValidity();
          return;
        }
        if (response.status === 413 || message.includes("too large"))
          throw new Error(en ? "Each file must be at most 10 MiB." : "每个附件不能超过 10 MiB。");
        if (message === "invalid image")
          throw new Error(en ? "Select a valid image." : "请上传有效的截图文件。");
        throw new Error(en ? "Could not submit. Try again later." : "提交失败，请稍后重试。");
      }
      const result = await response.json();
      reportForm.reset();
      output.textContent =
        (en ? "Report received · " : "反馈已收到 · ") + result.id;
    } catch (error) {
      output.classList.add("error");
      output.textContent = error.message;
    } finally {
      submit.disabled = false;
    }
  };
}

for (const copyFlatpak of document.querySelectorAll("#flatpak [data-copy]")) {
  if (!navigator.clipboard?.writeText) continue;
  copyFlatpak.hidden = false;
  const label = copyFlatpak.textContent;
  let reset;
  copyFlatpak.onclick = async () => {
    const commands = document.getElementById(copyFlatpak.dataset.copy);
    try {
      await navigator.clipboard.writeText(commands.textContent);
      copyFlatpak.textContent = en ? "Copied" : "已复制";
    } catch {
      window.getSelection()?.selectAllChildren(commands);
      copyFlatpak.textContent = en ? "Copy manually" : "请手动复制";
    }
    clearTimeout(reset);
    reset = setTimeout(() => { copyFlatpak.textContent = label; }, 2500);
  };
}
