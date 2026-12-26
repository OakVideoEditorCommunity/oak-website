import { defineConfig } from "vitepress";
import { copyFileSync } from "node:fs";
for (const asset of ["editor.png", "oak.svg"]) {
  copyFileSync("../web/static/" + asset, "public/" + asset);
}
import { lessons, sections } from "./contents.mts";
function locale(en: boolean) {
  const prefix = en ? "/en/" : "/";
  const items = (rows: string[][]) => rows.map(row=>({text:row[en?2:1],link:prefix+row[0]}));
  const intro = en?"Getting started":"入门指南";
  const reference = en?"Reference manual":"详细手册";
  return {
    label: en ? "English" : "简体中文",
    lang: en ? "en-US" : "zh-CN",
    description: en
      ? "Oak 0.6 video editing guide"
      : "Oak 0.6 视频剪辑使用手册",
    themeConfig: {
      nav: [
        {text:intro,link:prefix+"start"},
        {text:reference,link:prefix+"reference"},
        {
          text: en ? "Oak website" : "返回官网",
          link:
            (process.env.OAK_SITE || "https://www.oakvideoeditor.org") + prefix,
        },
      ],
      sidebar: [
        {text:en?"Guide home":"手册首页",link:prefix},
        {text:intro,items:items(lessons),collapsed:false},
        {text:reference,link:prefix+"reference",items:sections.map(section=>({
          text:en?section.en:section.zh, collapsed:true, items:items(section.items)
        }))},
      ],
      outline: { label: en ? "On this page" : "本页内容", level: 2 as const },
      docFooter: {
        prev: en ? "Previous" : "上一页",
        next: en ? "Next" : "下一页",
      },
      sidebarMenuLabel: en ? "Menu" : "目录",
      returnToTopLabel: en ? "Top" : "返回顶部",
      darkModeSwitchLabel: en ? "Appearance" : "外观",
      langMenuLabel: en ? "Language" : "语言",
    },
  };
}
export default defineConfig({
  title: "Oak Video Editor",
  base: process.env.PAGES_BASE || "/",
  appearance: "dark",
  lastUpdated: false,
  locales: { root: locale(false), en: locale(true) },
  themeConfig: {
    logo: "/oak.svg",
    i18nRouting: true,
    search: {
      provider: "local",
      options: {
        miniSearch: {
          options: {
            // Adjacent Chinese character pairs allow matching words inside sentences.
            tokenize: (text: string) => {
              const runs = text.match(/[\p{Script=Han}]+|[a-zA-Z0-9]+/gu) || [];
              return runs.flatMap(run => {
                if (run.length < 2 || /^[a-zA-Z0-9]/.test(run)) return [run];
                return Array.from({length: run.length - 1}, (_, i) => run.slice(i, i + 2));
              });
            },
          },
          searchOptions: { combineWith: "AND" },
        },
        locales: {
          root: {
            translations: {
              button: { buttonText: "搜索手册", buttonAriaLabel: "搜索手册" },
              modal: {
                noResultsText: "找不到相关内容",
                resetButtonTitle: "清空",
                footer: {
                  selectText: "选择",
                  navigateText: "切换",
                  closeText: "关闭",
                },
              },
            },
          },
        },
      },
    },
  },
});
