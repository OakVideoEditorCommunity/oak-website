<script setup lang="ts">
import {computed} from 'vue'
import {useData, withBase} from 'vitepress'
import {lessons, sections} from '../contents.mts'
const { lang }=useData()
const en=computed(()=>lang.value.startsWith('en'))
const href=(slug:string)=>withBase((en.value?'/en/':'/') + slug + '.html')
defineProps<{directory?:boolean}>()
</script>
<template>
  <section v-if="!directory" class="guide-home">
    <div class="intro-copy">
      <div class="edition">OAK VIDEO EDITOR　/　0.6</div>
      <h1>{{en?'Oak User Guide':'Oak 使用手册'}}</h1>
      <p>{{en?'Make a five-second test film with built-in tools, then bring your own footage to the timeline.':'从一段五秒的彩条测试片开始，学会剪辑、加字幕和导出，再用自己的素材讲一个故事。'}}</p>
      <div class="guide-links">
        <a :href="href('start')">{{en?'Getting started':'入门指南'}} →</a>
        <a :href="href('reference')">{{en?'Reference manual':'详细手册'}} →</a>
      </div>
    </div>
    <a :href="withBase('/editor.png')" target="_blank" rel="noopener"><img :src="withBase('/editor.png')" :alt="en?'Oak desktop workspace':'Oak 桌面工作区'"></a>
  </section>
  <div v-if="!directory" class="lesson-list">
    <h2>{{en?'Getting started':'入门指南'}}</h2>
    <a v-for="row in lessons" :key="row[0]" :href="href(row[0])"><span>{{row[1].slice(0,2)}}　→</span>{{row[en?2:1].slice(3)}}</a>
  </div>
  <div :class="['guide-topics',{directory}]">
    <h2 v-if="!directory"><a :href="href('reference')">{{en?'Reference manual':'详细手册'}} →</a></h2>
    <section v-for="section in sections" :key="section.en">
      <h3>{{en?section.en:section.zh}}</h3>
      <a v-for="row in section.items" :key="row[0]" :href="href(row[0])">{{row[en?2:1]}}</a>
    </section>
  </div>
</template>
