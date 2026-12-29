"use strict";
const t = (zh, english) => (en ? english : zh);
const signin = $("#signin"),
  dashboard = $("#dashboard"),
  notice = $("#notice");
const edit = $("#account-edit"),
  syncForm = $("#start-sync");
let actor = "",
  timer,
  page,
  generation = 0;
function resetSession() {
  generation++;
  actor = "";
  clearTimeout(timer);
  dashboard.hidden = true;
  signin.hidden = false;
  $(".results").replaceChildren();
  $("#people").replaceChildren();
  $("#sync-detail").textContent = "";
  clearPost();
  $("#post-list").replaceChildren();
  syncForm.reset();
  edit.reset();
  signin.reset();
}
async function api(path, data) {
  const before = generation;
  const res = await fetch(
    "/api/admin/" + path,
    data
      ? {
          method: "POST",
          headers: {
            "X-Oak-Request": "admin",
            "Content-Type": "application/json",
          },
          body: JSON.stringify(data),
        }
      : { cache: "no-store" },
  );
  if (before !== generation) throw new Error("");
  if (res.status === 401) {
    resetSession();
    throw new Error(
      path === "login"
        ? t(
            "账号或密码错误，或账号已停用。",
            "Invalid credentials or disabled account.",
          )
        : path === "session"
          ? ""
          : t("请重新登录。", "Please sign in again."),
    );
  }
  if (res.status === 429)
    throw new Error(
      t("尝试次数过多，请稍后重试。", "Too many attempts. Try again later."),
    );
  if (!res.ok) throw new Error(await res.text());
  return res.json();
}
function showError(error) {
  notice.textContent = error.message;
}
function bind(form, action) {
  form.onsubmit = async (event) => {
    event.preventDefault();
    notice.textContent = "";
    const submit = form.querySelector("button");
    submit.disabled = true;
    try {
      await action(Object.fromEntries(new FormData(form)));
    } catch (err) {
      showError(err);
    } finally {
      submit.disabled = form === syncForm && timer != null && page === "sync";
    }
  };
}
function openDashboard(user) {
  actor = user.username;
  signin.reset();
  signin.hidden = true;
  dashboard.hidden = false;
  $("#actor").textContent = actor;
  openPage(location.hash.slice(1));
}
bind(signin, async (data) => openDashboard(await api("login", data)));
$("#logout").onclick = async () => {
  try {
    await api("logout", {});
    resetSession();
    notice.textContent = "";
  } catch (err) {
    showError(err);
  }
};
function openPage(name) {
  clearTimeout(timer);
  timer = null;
  notice.textContent = "";
  page = ["sync", "accounts", "feedback", "announcements"].includes(name) ? name : "sync";
  for (const button of document.querySelectorAll("[data-page]")) {
    const active = button.dataset.page === page;
    button.setAttribute("aria-pressed", String(active));
    $("#" + button.dataset.page).hidden = !active;
  }
  if (page === "sync") poll();
  if (page === "announcements") loadPosts().catch(showError);
  if (page === "feedback") loadReports().catch(showError);
  if (page === "accounts") {
    editMode();
    loadAccounts().catch(showError);
  }
}
for (const button of document.querySelectorAll("[data-page]"))
  button.onclick = () => {
    history.replaceState(null, "", "#" + button.dataset.page);
    openPage(button.dataset.page);
  };
const stages = {
  github: t("读取 GitHub 发布记录", "Fetching GitHub releases"),
  validate: t("校验安装包信息", "Checking package metadata"),
  save: t("保存发布列表", "Saving release list"),
  mirror: t("镜像安装包", "Mirroring packages"),
  finalize: t("更新下载链接", "Updating download links"),
  done: t("同步完成", "Sync complete"),
  error: t("同步失败", "Sync failed"),
};
function renderProgress(p) {
  const progress = $("progress");
  const mb = (n) => (n / 1048576).toFixed(1) + " MiB";
  const part = p.size > 0 ? Math.min(p.bytes / p.size, 1) : 0;
  const details = [];
  $("#stage").textContent = stages[p.stage] || t("尚未同步", "No sync yet");
  if (p.running && p.stage === "github" && p.size > 0) {
    progress.value = part;
    $("#percent").textContent = mb(p.bytes) + " / " + mb(p.size);
  } else if (p.running && !p.total) {
    progress.removeAttribute("value");
    $("#percent").textContent = p.bytes ? mb(p.bytes) : "";
  } else {
    progress.value =
      p.stage === "done"
        ? 1
        : p.total
          ? Math.min((p.completed + part) / p.total, 0.999)
          : 0;
    $("#percent").textContent = Math.floor(progress.value * 100) + "%";
  }
  if (p.actor)
    details.push(
      [
        p.actor,
        p.tag,
        p.last_finished_at && new Date(p.last_finished_at).toLocaleString(),
      ]
        .filter(Boolean)
        .join(" · "),
    );
  if (p.releases) details.push(t("版本", "Releases") + " " + p.releases);
  if (p.total)
    details.push(
      t("已处理", "Processed") +
        " " +
        p.completed +
        " / " +
        p.total +
        " · " +
        t("跳过", "Skipped") +
        " " +
        p.skipped,
    );
  if (p.file)
    details.push(
      p.file +
        " · " +
        mb(p.bytes) +
        " / " +
        mb(p.size) +
        " · " +
        t("尝试", "Attempt") +
        " " +
        p.attempt,
    );
  if (p.failed?.length)
    details.push(t("失败文件", "Failed files") + "\n" + p.failed.join("\n"));
  if (p.last_result)
    details.push(
      !en && p.stage === "done"
        ? p.last_result.includes("R2 mirror disabled")
          ? "已更新发布列表，未启用 R2 镜像。"
          : "已完成镜像检查。"
        : p.last_result,
    );
  $("#sync-detail").textContent = details.join("\n");
  syncForm.querySelector("button").disabled = p.running;
}
async function poll() {
  clearTimeout(timer);
  timer = null;
  if (!actor || page !== "sync") return;
  try {
    const status = await api("releases/sync/status");
    if (!actor || page !== "sync") return;
    renderProgress(status);
    if (status.running) timer = setTimeout(poll, 650);
  } catch (err) {
    showError(err);
    if (actor && page === "sync") timer = setTimeout(poll, 4000);
  }
}
bind(syncForm, async (data) => {
  renderProgress({ stage: "github", running: true });
  try {
    await api("releases/sync", data);
  } finally {
    await poll();
  }
});
async function loadReports() {
  const { reports } = await api("bug-reports");
  const output = $(".results");
  output.replaceChildren();
  if (!reports.length) output.textContent = t("暂无反馈", "No reports yet");
  for (const report of reports) {
    const item = document.createElement("details"),
      summary = document.createElement("summary");
    summary.textContent = report.title + " · " + report.app_version;
    item.append(
      summary,
      [
        new Date(report.created_at).toLocaleString(),
        "ID · " + report.id,
        report.email && t("邮箱 · ", "Email · ") + report.email,
        report.contact && t("其他联系方式 · ", "Contact · ") + report.contact,
        report.os && t("操作系统 · ", "OS · ") + report.os,
        report.cpu && "CPU · " + report.cpu,
        report.gpu && "GPU · " + report.gpu,
        report.ram && t("内存 · ", "RAM · ") + report.ram + " GB",
        report.steps && t("\n复现步骤\n", "\nSteps to reproduce\n") + report.steps,
        report.expected && t("\n预期结果\n", "\nExpected result\n") + report.expected,
        report.steps ? t("\n实际表现\n", "\nActual result\n") + report.content : report.content,
      ]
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
}
$("#reload").onclick = () => loadReports().catch(showError);
function editMode(name = "") {
  edit.reset();
  edit.elements.username.readOnly = !!name;
  edit.elements.username.value = name;
  edit.elements.currentPassword.parentElement.hidden = name !== actor;
  edit.elements.currentPassword.required = name === actor;
  $("#cancel").hidden = !name;
  $("#edit-title").textContent = name
    ? t("修改密码", "Change password")
    : t("添加管理员", "Add administrator");
  if (name) edit.elements.password.focus();
}
$("#cancel").onclick = () => editMode();
function control(title, action) {
  const b = document.createElement("button");
  b.textContent = title;
  b.onclick = action;
  return b;
}
async function loadAccounts() {
  const { accounts } = await api("accounts");
  const people = $("#people");
  people.replaceChildren();
  for (const account of accounts) {
    const name = account.username;
    const row = document.createElement("div"),
      label = document.createElement("strong");
    row.className = "admin-line";
    label.textContent =
      name +
      (name === actor
        ? t("（当前账号）", " (you)")
        : account.disabled
          ? t("（已停用）", " (disabled)")
          : "");
    row.append(
      label,
      control(t("改密码", "Password"), () => editMode(name)),
    );
    if (name !== actor) {
      const title = account.disabled
        ? t("启用", "Enable")
        : t("停用", "Disable");
      row.append(
        control(title, async () => {
          if (!confirm(title + " " + name + "?")) return;
          try {
            await api("accounts", {
              username: name,
              action: account.disabled ? "enable" : "disable",
            });
            await loadAccounts();
          } catch (err) {
            showError(err);
          }
        }),
      );
    }
    people.append(row);
  }
}
bind(edit, async (data) => {
  const change = edit.elements.username.readOnly;
  await api("accounts", { ...data, action: change ? "password" : "create" });
  if (change && data.username === actor) {
    resetSession();
    notice.textContent = t(
      "密码已更新，请重新登录。",
      "Password changed. Sign in again.",
    );
    return;
  }
  editMode();
  await loadAccounts();
  notice.textContent = t("已保存", "Saved");
});
window.addEventListener("pageshow", (event) => {
  if (event.persisted) location.reload();
});
api("session").then(openDashboard).catch(showError);

const postForm = $("#post-form"), composer = $("#composer"), preview = $("#post-preview");
let post, english, dirty = false, previewID = 0;
function clearPost() {
  post = null;
  dirty = false;
  previewID++;
  postForm.reset();
  composer.hidden = preview.hidden = true;
  $("#post-meta").textContent = "";
  $("#post-preview h3").textContent = "";
  $("#post-preview .notes").replaceChildren();
}
function switchLanguage(useEnglish) {
  english = useEnglish;
  $("#copy-zh").hidden = english;
  $("#copy-en").hidden = !english;
  $("#post-language").textContent = english ? "切换至中文" : "Switch to English";
  preview.hidden = true;
  previewID++;
}
function discard() {
  return !dirty || confirm(t("放弃未保存的修改？", "Discard unsaved changes?"));
}
function editPost(item = {}) {
  if (!discard()) return;
  clearPost();
  post = item;
  composer.hidden = false;
  for (const key of ["title","body","titleEN","bodyEN"]) {
    postForm.elements[key].value = item[key] || "";
  }
  switchLanguage(en);
  $("#post-meta").textContent = item.published ? t("已发布", "Published") : t("草稿", "Draft");
  $("#draft-post").textContent = item.published ? t("撤下并存为草稿","Unpublish to draft") : t("保存草稿","Save draft");
  $("#publish-post").textContent = item.published ? t("更新公告","Update live post") : t("发布公告","Publish");
  composer.scrollIntoView({block:"start"});
}
async function loadPosts() {
  const list = await api("announcements");
  const rows = $("#post-list");
  rows.replaceChildren();
  if (!list.length) rows.textContent = t("还没有公告。","No announcements yet.");
  for (const item of list) {
    const row = document.createElement("button");
    row.className = "post-row";
    const state = document.createElement("span");
    state.className = item.published ? "tag rec" : "tag arch";
    state.textContent = item.published ? t("已发布","Live") : t("草稿","Draft");
    const title = document.createElement("strong");
    title.textContent = (en && item.titleEN) || item.title || item.titleEN;
    const meta = document.createElement("small");
    meta.textContent = item.editor + " · " + new Date(item.updated).toLocaleDateString();
    row.append(state,title,meta);
    row.onclick = () => editPost(item);
    rows.append(row);
  }
}
$("#new-post").onclick = () => editPost();
$("#close-post").onclick = () => { if (discard()) clearPost(); };
$("#post-language").onclick = () => switchLanguage(!english);
postForm.oninput = () => { dirty = true; preview.hidden = true; previewID++; };
window.addEventListener("beforeunload", (event) => {
  if (dirty) { event.preventDefault(); event.returnValue = ""; }
});
$("#preview-post").onclick = async () => {
  const id = ++previewID;
  const values = Object.fromEntries(new FormData(postForm));
  const suffix = english ? "EN" : "";
  try {
    const result = await api("announcements", {action:"preview",body:values["body"+suffix]});
    if (id !== previewID) return;
    $("#post-preview h3").textContent = values["title"+suffix];
    // Only render HTML returned by the same Goldmark renderer as the public page.
    $("#post-preview .notes").innerHTML = result.html;
    preview.hidden = false;
    preview.scrollIntoView({block:"nearest"});
  } catch (error) { showError(error); }
};
postForm.onsubmit = async (event) => {
  event.preventDefault();
  const action = event.submitter?.value;
  if (!action || !post) return;
  const values = Object.fromEntries(new FormData(postForm));
  const zh = !!values.title.trim(), enCopy = !!values.titleEN.trim();
  if ((!zh && !enCopy) || zh !== !!values.body.trim() || enCopy !== !!values.bodyEN.trim()) {
    notice.textContent = t("请为每种使用的语言填写标题和正文。","Each language used needs both a title and text.");
    return;
  }
  if (action === "publish" && !confirm(t("立即公开这条公告？","Make this announcement public now?"))) return;
  if (action === "draft" && post.published && !confirm(t("撤下这条公告并保存为草稿？","Remove this post from public view and save as a draft?"))) return;
  const controls = $("#announcements").querySelectorAll("input, textarea, button");
  controls.forEach(el => el.disabled = true);
  try {
    await api("announcements",{...values,action,id:post.id,revision:post.revision});
    clearPost();
    notice.textContent = action === "publish" ? t("公告已发布。","Published.") : t("草稿已保存。","Draft saved.");
    await loadPosts();
  } catch (error) {
    if (error.message.trim() === "conflict") {
      notice.textContent = t("其他管理员已修改这条公告。请复制你的修改，再从列表打开最新版本。","Another admin updated this post. Copy your changes and reopen the latest version.");
      await loadPosts().catch(showError);
    } else showError(error);
  } finally { controls.forEach(el => el.disabled = false); }
};
