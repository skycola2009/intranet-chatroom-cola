<template>
  <div class="page">
    <div ref="landingEl" class="landing">
    <!-- 背景层：极淡金光晕 + Art Deco 细金框 -->
    <div class="bg" aria-hidden="true">
      <div class="bg-glow"></div>
      <canvas ref="particleCanvas" class="particle-canvas"></canvas>
      <div class="frame">
        <span class="tick tl"></span>
        <span class="tick tr"></span>
        <span class="tick bl"></span>
        <span class="tick br"></span>
      </div>
    </div>

    <!-- 顶部导航 -->
    <header class="nav">
      <div class="brand">
        <img src="/brand.ico" alt="" class="brand-mark" />
        <span class="brand-name">内网聊天室</span>
      </div>
      <div class="nav-right">
        <span class="host mono">{{ host }}</span>
        <button class="nav-link" @click="scrollFeatures">功能</button>
        <button class="nav-cta" @click="enter">{{ isLoggedIn ? '继续聊天' : '进入聊天室' }}</button>
      </div>
    </header>

    <!-- 首屏主体 -->
    <main class="hero">
      <section class="hero-copy">
        <p class="eyebrow"><span class="live-dot"></span>局域网即时通讯 · v1.0</p>
        <h1 class="headline">内网聊天室</h1>
        <p class="subhead">为学校机房而生的即时通讯</p>
        <p class="lede">无需安装，打开浏览器即用。单文件部署、消息全量留存，20 人同时在线也能流畅收发。</p>
        <div class="actions">
          <button class="cta" @click="enter">进入聊天室</button>
          <button class="cta-ghost" @click="scrollFeatures">了解功能</button>
        </div>
        <ul class="meta">
          <li>20 并发</li>
          <li>单文件部署</li>
          <li>消息全量留存</li>
        </ul>
      </section>

      <section ref="visualEl" class="hero-visual" aria-label="聊天界面预览">
        <div class="visual-parallax">
          <!-- 局域网拓扑：节点 + 连线 + 信号脉冲 + 数据包 -->
          <svg class="mesh" viewBox="0 0 620 620" fill="none" aria-hidden="true">
            <g stroke="rgba(255,192,0,0.13)" stroke-width="1">
              <line x1="80" y1="128" x2="310" y2="310" />
              <line x1="80" y1="128" x2="198" y2="74" />
              <line x1="62" y1="336" x2="310" y2="310" />
              <line x1="126" y1="536" x2="310" y2="310" />
              <line x1="126" y1="536" x2="252" y2="566" />
              <line x1="532" y1="96" x2="310" y2="310" />
              <line x1="532" y1="96" x2="412" y2="64" />
              <line x1="572" y1="304" x2="310" y2="310" />
              <line x1="520" y1="534" x2="310" y2="310" />
              <line x1="520" y1="534" x2="402" y2="572" />
            </g>
            <g fill="rgba(255,192,0,0.4)">
              <circle cx="198" cy="74" r="2.5" />
              <circle cx="412" cy="64" r="2.5" />
              <circle cx="252" cy="566" r="2.5" />
              <circle cx="402" cy="572" r="2.5" />
            </g>
            <g fill="#ffc000">
              <circle cx="80" cy="128" r="4" />
              <circle cx="532" cy="96" r="4" />
              <circle cx="126" cy="536" r="4" />
              <circle cx="572" cy="304" r="4" />
            </g>
            <circle class="ping" cx="80" cy="128" r="4" />
            <circle class="ping" cx="532" cy="96" r="4" style="animation-delay: 1.1s" />
            <circle class="ping" cx="126" cy="536" r="4" style="animation-delay: 1.9s" />
            <circle r="3" fill="#ffc000">
              <animateMotion dur="4.2s" repeatCount="indefinite" path="M80,128 L310,310" />
            </circle>
            <circle r="3" fill="#ffc000">
              <animateMotion dur="5.6s" repeatCount="indefinite" path="M532,96 L310,310" />
            </circle>
          </svg>

          <!-- 真实聊天窗口预览 -->
          <div class="window">
            <div class="window-bar">
              <span class="win-dot"></span>
              <span class="win-title">高一(3)班</span>
              <span class="win-status"><span class="live-dot"></span>20 人在线</span>
            </div>
            <div class="window-body">
              <div class="notice">@ 你在群聊中被提及</div>
              <div class="msg">
                <span class="avatar">林</span>
                <div class="bubble">今晚七点机房自习，记得带作业本</div>
              </div>
              <div class="msg">
                <span class="avatar">陈</span>
                <div class="bubble"><span class="mention">@林小雨</span> 收到，准时到</div>
              </div>
              <div class="msg mine">
                <div class="bubble">我来开门</div>
                <span class="avatar">我</span>
              </div>
              <div class="recall">陈默 撤回了一条消息</div>
              <div class="typing-row">
                <span class="avatar">陈</span>
                <span class="typing"><i></i><i></i><i></i></span>
              </div>
            </div>
            <div class="window-input">
              <span class="input-ghost">输入消息，@提及成员</span>
              <span class="send">发送</span>
            </div>
          </div>
        </div>
      </section>
    </main>

    <!-- 功能条 -->
    <footer ref="featuresEl" class="features" :class="{ revealed: featuresRevealed }">
      <div class="feature"><span class="idx mono">01</span><span class="label">群聊与私聊</span></div>
      <div class="feature"><span class="idx mono">02</span><span class="label">@ 提及提醒</span></div>
      <div class="feature"><span class="idx mono">03</span><span class="label">消息撤回</span></div>
      <div class="feature"><span class="idx mono">04</span><span class="label">管理后台</span></div>
    </footer>
    </div>

    <!-- 功能详情 -->
    <section
      ref="featureSectionEl"
      class="feature-section"
      :class="{ revealed: featureSectionRevealed }"
      @mousemove="onFeatureMouseMove"
    >
      <div class="section-head">
        <p class="eyebrow"><span class="live-dot"></span>功能</p>
        <h2 class="section-title">机房里的每一件小事，<br />都照顾到了</h2>
        <p class="section-lede">从建群、@ 提醒，到撤回与后台管理，按真实课堂的使用习惯打磨。</p>
        <button class="cta section-cta" @click="enter">进入聊天室</button>
      </div>
      <div class="feature-list">
        <article v-for="(f, i) in features" :key="f.title" class="feat">
          <span class="feat-idx mono">{{ String(i + 1).padStart(2, '0') }}</span>
          <span class="feat-icon"><component :is="f.icon" :size="19" :stroke-width="1.5" /></span>
          <div class="feat-body">
            <h3 class="feat-title">{{ f.title }}</h3>
            <p class="feat-desc">{{ f.desc }}</p>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { MessagesSquare, AtSign, RotateCcw, UserPlus, ShieldCheck, LayoutDashboard } from 'lucide-vue-next'

const router = useRouter()

const host = ref('')
const token = ref('')
const landingEl = ref<HTMLElement | null>(null)
const visualEl = ref<HTMLElement | null>(null)
const featuresEl = ref<HTMLElement | null>(null)
const featuresRevealed = ref(false)
const featureSectionEl = ref<HTMLElement | null>(null)
const featureSectionRevealed = ref(false)
const particleCanvas = ref<HTMLCanvasElement | null>(null)

const isLoggedIn = computed(() => !!token.value)

const features = [
  { icon: MessagesSquare, title: '群聊与私聊', desc: '创建班级群、邀请同学；群主与管理员可禁言、踢人、设置管理。' },
  { icon: AtSign, title: '@ 提及提醒', desc: '输入 @ 模糊筛选成员，被提及的同学会收到系统通知。' },
  { icon: RotateCcw, title: '消息撤回', desc: '3 分钟内可撤回，撤回后保留「XXX 撤回了一条消息」提示。' },
  { icon: UserPlus, title: '好友系统', desc: '搜索用户、发送申请、同意或拒绝，结果实时推送到双方。' },
  { icon: ShieldCheck, title: '安全与验证', desc: '注册人机验证、登录多次失败触发验证码、封禁即时下线。' },
  { icon: LayoutDashboard, title: '管理后台', desc: '用户与群组管理、消息清理、统计大屏与操作日志。' }
]

// —— 首屏粒子网络 ——
interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  r: number
}

let particles: Particle[] = []
let particleRaf = 0
let particleResizeTimer = 0
const pointer = { x: -9999, y: -9999 }

function layoutParticles() {
  const canvas = particleCanvas.value
  if (!canvas) return
  const w = canvas.clientWidth
  const h = canvas.clientHeight
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  canvas.width = Math.max(1, Math.floor(w * dpr))
  canvas.height = Math.max(1, Math.floor(h * dpr))
  const count = Math.min(80, Math.max(32, Math.floor((w * h) / 16000)))
  particles = Array.from({ length: count }, () => ({
    x: Math.random() * w,
    y: Math.random() * h,
    vx: (Math.random() - 0.5) * 0.28,
    vy: (Math.random() - 0.5) * 0.28,
    r: Math.random() * 1.5 + 0.7
  }))
}

function drawParticles() {
  const canvas = particleCanvas.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  const w = canvas.clientWidth
  const h = canvas.clientHeight
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  ctx.clearRect(0, 0, w, h)

  const linkDist = 118

  for (const p of particles) {
    p.x += p.vx
    p.y += p.vy

    const dx = p.x - pointer.x
    const dy = p.y - pointer.y
    const dist = Math.hypot(dx, dy)
    if (dist < 130 && dist > 0.01) {
      const force = (1 - dist / 130) * 0.6
      p.x += (dx / dist) * force
      p.y += (dy / dist) * force
    }

    if (p.x < -8) p.x = w + 8
    if (p.x > w + 8) p.x = -8
    if (p.y < -8) p.y = h + 8
    if (p.y > h + 8) p.y = -8
  }

  for (let i = 0; i < particles.length; i++) {
    const a = particles[i]
    for (let j = i + 1; j < particles.length; j++) {
      const b = particles[j]
      const dx = a.x - b.x
      const dy = a.y - b.y
      const d2 = dx * dx + dy * dy
      if (d2 < linkDist * linkDist) {
        ctx.strokeStyle = `rgba(255, 192, 0, ${(1 - Math.sqrt(d2) / linkDist) * 0.16})`
        ctx.lineWidth = 1
        ctx.beginPath()
        ctx.moveTo(a.x, a.y)
        ctx.lineTo(b.x, b.y)
        ctx.stroke()
      }
    }
  }

  for (const p of particles) {
    ctx.beginPath()
    ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2)
    ctx.fillStyle = 'rgba(255, 192, 0, 0.6)'
    ctx.fill()
  }

  particleRaf = requestAnimationFrame(drawParticles)
}

function startParticles() {
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduceMotion) return
  layoutParticles()
  drawParticles()
}

function onParticleResize() {
  if (particleResizeTimer) window.clearTimeout(particleResizeTimer)
  particleResizeTimer = window.setTimeout(layoutParticles, 200)
}

function updatePointer(e: MouseEvent) {
  const canvas = particleCanvas.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  pointer.x = e.clientX - rect.left
  pointer.y = e.clientY - rect.top
}

function onFeatureMouseMove(e: MouseEvent) {
  const el = featureSectionEl.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  el.style.setProperty('--mx', `${e.clientX - rect.left}px`)
  el.style.setProperty('--my', `${e.clientY - rect.top}px`)
}

let raf = 0
let observer: IntersectionObserver | null = null
let sectionObserver: IntersectionObserver | null = null

function onMouseMove(e: MouseEvent) {
  if (raf) return
  raf = requestAnimationFrame(() => {
    raf = 0
    updatePointer(e)
    if (!landingEl.value || !visualEl.value) return
    const rect = landingEl.value.getBoundingClientRect()
    const px = (e.clientX - rect.left) / rect.width - 0.5
    const py = (e.clientY - rect.top) / rect.height - 0.5
    visualEl.value.style.setProperty('--px', String(px))
    visualEl.value.style.setProperty('--py', String(py))
  })
}

onMounted(() => {
  host.value = window.location.host
  token.value = localStorage.getItem('token') || ''

  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (!reduceMotion) {
    window.addEventListener('mousemove', onMouseMove, { passive: true })
    window.addEventListener('resize', onParticleResize)
    startParticles()
  }

  if (featuresEl.value) {
    observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          featuresRevealed.value = true
          observer?.disconnect()
        }
      },
      { threshold: 0.25 }
    )
    observer.observe(featuresEl.value)
  }

  if (featureSectionEl.value) {
    sectionObserver = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          featureSectionRevealed.value = true
          sectionObserver?.disconnect()
        }
      },
      { threshold: 0.12 }
    )
    sectionObserver.observe(featureSectionEl.value)
  }
})

onUnmounted(() => {
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('resize', onParticleResize)
  if (raf) cancelAnimationFrame(raf)
  if (particleRaf) cancelAnimationFrame(particleRaf)
  if (particleResizeTimer) window.clearTimeout(particleResizeTimer)
  observer?.disconnect()
  sectionObserver?.disconnect()
})

function enter() {
  router.push({ name: isLoggedIn.value ? 'chat' : 'login' })
}

function scrollFeatures() {
  featureSectionEl.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<style scoped>
.landing {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  padding: 0 40px;
  background: var(--bg-canvas);
  overflow: hidden;
}

/* ---------- 背景 ---------- */
.bg {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 0;
}
.bg-glow {
  position: absolute;
  inset: 0;
  background: radial-gradient(90% 70% at 72% 34%, rgba(255, 192, 0, 0.045), transparent 62%);
}
.particle-canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0.9;
}
.frame {
  position: absolute;
  inset: 24px;
  border: 1px solid rgba(255, 192, 0, 0.07);
}
.tick {
  position: absolute;
  width: 14px;
  height: 14px;
}
.tick.tl {
  top: -1px;
  left: -1px;
  border-top: 1px solid var(--gold);
  border-left: 1px solid var(--gold);
  opacity: 0.5;
}
.tick.tr {
  top: -1px;
  right: -1px;
  border-top: 1px solid var(--gold);
  border-right: 1px solid var(--gold);
  opacity: 0.5;
}
.tick.bl {
  bottom: -1px;
  left: -1px;
  border-bottom: 1px solid var(--gold);
  border-left: 1px solid var(--gold);
  opacity: 0.5;
}
.tick.br {
  bottom: -1px;
  right: -1px;
  border-bottom: 1px solid var(--gold);
  border-right: 1px solid var(--gold);
  opacity: 0.5;
}

/* ---------- 导航 ---------- */
.nav {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 76px;
  flex-shrink: 0;
  animation: fade-down 520ms var(--ease-productive) both;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}
.brand-mark {
  width: 26px;
  height: 26px;
  border-radius: 6px;
  object-fit: contain;
}
.brand-name {
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--text);
}
.nav-right {
  display: flex;
  align-items: center;
  gap: 20px;
}
.host {
  font-size: 12px;
  color: var(--text-dim);
}
.mono {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace;
  font-variant-numeric: tabular-nums;
}
.nav-link {
  border: none;
  background: none;
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  padding: 4px 0;
  transition: color var(--dur-hover) var(--ease-productive);
}
.nav-link:hover {
  color: var(--gold);
}
.nav-cta {
  border: 1px solid rgba(255, 192, 0, 0.35);
  background: transparent;
  color: var(--text);
  font-size: 13px;
  padding: 7px 16px;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: border-color var(--dur-hover) var(--ease-productive),
    color var(--dur-hover) var(--ease-productive),
    background-color var(--dur-hover) var(--ease-productive);
}
.nav-cta:hover {
  border-color: var(--gold);
  color: var(--gold);
  background: rgba(255, 192, 0, 0.06);
}

/* ---------- 首屏 ---------- */
.hero {
  position: relative;
  z-index: 1;
  flex: 1;
  display: grid;
  grid-template-columns: 1.02fr 0.98fr;
  align-items: center;
  gap: 56px;
  padding: 24px 0 40px;
}
.hero-copy {
  max-width: 540px;
}
.eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 20px;
  font-size: 13px;
  color: var(--gold);
  letter-spacing: 0.03em;
}
.live-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--gold);
  box-shadow: 0 0 0 3px rgba(255, 192, 0, 0.14);
  flex-shrink: 0;
  animation: live-pulse 2.2s var(--ease-productive) infinite;
}
.headline {
  margin: 0;
  font-size: clamp(46px, 5.4vw, 76px);
  font-weight: 600;
  line-height: 1.05;
  letter-spacing: -0.02em;
  color: var(--text);
}
.subhead {
  margin: 18px 0 0;
  font-size: 20px;
  font-weight: 500;
  color: var(--text-secondary);
  letter-spacing: 0.01em;
}
.lede {
  margin: 16px 0 0;
  max-width: 440px;
  font-size: 14px;
  line-height: 1.8;
  color: var(--text-dim);
}
.actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 32px;
}
.cta {
  position: relative;
  overflow: hidden;
  border: none;
  background: var(--gold);
  color: #000;
  font-size: 14px;
  font-weight: 600;
  height: 44px;
  padding: 0 26px;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: background-color var(--dur-hover) var(--ease-productive),
    box-shadow var(--dur-hover) var(--ease-productive),
    transform 80ms var(--ease-productive);
}
.cta::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 40%;
  background: linear-gradient(100deg, transparent, rgba(255, 255, 255, 0.45), transparent);
  transform: translateX(-170%) skewX(-20deg);
  opacity: 0;
  pointer-events: none;
}
.cta:hover {
  background: var(--gold-hover);
  box-shadow: 0 0 18px rgba(255, 192, 0, 0.24);
}
.cta:hover::after {
  animation: shine 720ms var(--ease-productive);
}
.cta:active {
  transform: scale(0.97);
}
.cta-ghost {
  border: 1px solid rgba(255, 192, 0, 0.3);
  background: transparent;
  color: var(--text);
  font-size: 14px;
  height: 44px;
  padding: 0 24px;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: border-color var(--dur-hover) var(--ease-productive),
    color var(--dur-hover) var(--ease-productive),
    background-color var(--dur-hover) var(--ease-productive);
}
.cta-ghost:hover {
  border-color: var(--gold);
  color: var(--gold);
  background: rgba(255, 192, 0, 0.06);
}
.meta {
  display: flex;
  gap: 20px;
  margin: 36px 0 0;
  padding: 0;
  list-style: none;
}
.meta li {
  position: relative;
  font-size: 12px;
  color: var(--text-dim);
  letter-spacing: 0.02em;
}
.meta li + li::before {
  content: '';
  position: absolute;
  left: -10px;
  top: 50%;
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: var(--text-dim);
  transform: translateY(-50%);
}

/* ---------- 视觉：拓扑 + 聊天窗口 ---------- */
.hero-visual {
  position: relative;
  min-height: 520px;
  animation: rise 720ms var(--ease-productive) 220ms both;
}
.visual-parallax {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  transform: translate(calc(var(--px, 0) * 9px), calc(var(--py, 0) * 9px));
  transition: transform 420ms var(--ease-productive);
}
.mesh {
  position: absolute;
  width: 128%;
  height: 128%;
  max-width: none;
  pointer-events: none;
  opacity: 0.9;
  transform: translate(calc(var(--px, 0) * -16px), calc(var(--py, 0) * -16px));
  transition: transform 420ms var(--ease-productive);
}
.mesh .ping {
  fill: none;
  stroke: var(--gold);
  stroke-width: 1;
  transform-box: fill-box;
  transform-origin: center;
  animation: ping 2.8s var(--ease-productive) infinite;
}
.window {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 430px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 18px;
  box-shadow: 0 40px 90px rgba(0, 0, 0, 0.75);
  overflow: hidden;
  transform: perspective(1300px) rotateX(calc(var(--py, 0) * -7deg)) rotateY(calc(var(--px, 0) * 7deg));
  transition: transform 320ms var(--ease-productive);
  transform-style: preserve-3d;
}
/* 旋转金色描边（uiverse 风格） */
@property --angle {
  syntax: '<angle>';
  initial-value: 0deg;
  inherits: false;
}
.window::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 18px;
  padding: 1px;
  background: conic-gradient(
    from var(--angle),
    transparent 0deg,
    rgba(255, 192, 0, 0.55) 40deg,
    transparent 100deg,
    transparent 360deg
  );
  -webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0);
  -webkit-mask-composite: xor;
  mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0);
  mask-composite: exclude;
  pointer-events: none;
  animation: border-spin 6s linear infinite;
}
@keyframes border-spin {
  to {
    --angle: 360deg;
  }
}
.window::before {
  content: '';
  position: absolute;
  top: 0;
  left: 28px;
  right: 28px;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--gold) 20%, var(--gold) 80%, transparent);
  opacity: 0.65;
}
.window-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 46px;
  padding: 0 16px;
  border-bottom: 1px solid var(--border);
}
.win-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--gold);
  box-shadow: 0 0 0 3px rgba(255, 192, 0, 0.12);
}
.win-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}
.win-status {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  font-size: 11px;
  color: var(--text-dim);
}
.win-status .live-dot {
  width: 5px;
  height: 5px;
  box-shadow: none;
}
.window-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}
/* 消息逐条入场 */
.window-body > * {
  opacity: 0;
  animation: msg-in 460ms var(--ease-productive) both;
}
.window-body > :nth-child(1) {
  animation-delay: 480ms;
}
.window-body > :nth-child(2) {
  animation-delay: 760ms;
}
.window-body > :nth-child(3) {
  animation-delay: 1040ms;
}
.window-body > :nth-child(4) {
  animation-delay: 1320ms;
}
.window-body > :nth-child(5) {
  animation-delay: 1600ms;
}
.window-body > :nth-child(6) {
  animation-delay: 1800ms;
}
.notice {
  align-self: center;
  padding: 4px 10px;
  border-radius: 20px;
  border: 1px solid rgba(255, 192, 0, 0.22);
  background: rgba(255, 192, 0, 0.06);
  font-size: 11px;
  color: var(--gold);
}
.msg {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.msg.mine {
  justify-content: flex-end;
}
.avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 1px solid rgba(255, 192, 0, 0.3);
  background: rgba(255, 192, 0, 0.08);
  color: var(--gold);
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
  margin-top: 2px;
}
.bubble {
  max-width: 74%;
  padding: 8px 12px;
  border-radius: 12px;
  border-bottom-left-radius: 4px;
  background: var(--surface-raised);
  border: 1px solid var(--border);
  color: var(--text);
  font-size: 13px;
  line-height: 1.55;
  word-break: break-word;
}
.msg.mine .bubble {
  background: rgba(255, 192, 0, 0.09);
  border-color: rgba(255, 192, 0, 0.24);
  border-bottom-left-radius: 12px;
  border-bottom-right-radius: 4px;
}
.mention {
  color: var(--gold);
}
.recall {
  align-self: center;
  font-size: 11px;
  color: var(--text-dim);
}
.typing-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.typing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 9px 13px;
  border-radius: 12px;
  border-bottom-left-radius: 4px;
  background: var(--surface-raised);
  border: 1px solid var(--border);
}
.typing i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--text-dim);
  animation: typing-bounce 1.2s var(--ease-productive) infinite;
}
.typing i:nth-child(2) {
  animation-delay: 0.15s;
}
.typing i:nth-child(3) {
  animation-delay: 0.3s;
}
.window-input {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 16px 16px;
  padding: 8px 8px 8px 16px;
  border-radius: 18px;
  border: 1px solid var(--border);
  background: var(--bg-alt);
}
.input-ghost {
  flex: 1;
  font-size: 12px;
  color: var(--text-dim);
}
.send {
  padding: 6px 16px;
  border-radius: 12px;
  background: var(--gold);
  color: #000;
  font-size: 12px;
  font-weight: 600;
}

/* ---------- 功能条 ---------- */
.features {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 0;
  height: 72px;
  flex-shrink: 0;
  border-top: 1px solid var(--border);
}
.feature {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex: 1;
  padding: 0 24px;
  border-left: 1px solid var(--border);
  opacity: 0;
  transform: translateY(12px);
  transition: opacity 520ms var(--ease-productive), transform 520ms var(--ease-productive);
}
.feature:first-child {
  padding-left: 0;
  border-left: none;
}
.features.revealed .feature {
  opacity: 1;
  transform: translateY(0);
}
.features.revealed .feature:nth-child(1) {
  transition-delay: 0ms;
}
.features.revealed .feature:nth-child(2) {
  transition-delay: 90ms;
}
.features.revealed .feature:nth-child(3) {
  transition-delay: 180ms;
}
.features.revealed .feature:nth-child(4) {
  transition-delay: 270ms;
}
.idx {
  font-size: 11px;
  color: var(--gold-deep);
}
.label {
  font-size: 13px;
  color: var(--text-secondary);
}

/* ---------- 首屏文案入场 ---------- */
.hero-copy > * {
  animation: rise 620ms var(--ease-productive) both;
}
.hero-copy > *:nth-child(1) {
  animation-delay: 40ms;
}
.hero-copy > *:nth-child(2) {
  animation-delay: 100ms;
}
.hero-copy > *:nth-child(3) {
  animation-delay: 160ms;
}
.hero-copy > *:nth-child(4) {
  animation-delay: 220ms;
}
.hero-copy > *:nth-child(5) {
  animation-delay: 280ms;
}
.hero-copy > *:nth-child(6) {
  animation-delay: 340ms;
}

/* ---------- keyframes ---------- */
@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(14px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@keyframes fade-down {
  from {
    opacity: 0;
    transform: translateY(-8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@keyframes msg-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@keyframes typing-bounce {
  0%,
  60%,
  100% {
    transform: translateY(0);
    opacity: 0.45;
  }
  30% {
    transform: translateY(-4px);
    opacity: 1;
  }
}
@keyframes ping {
  0% {
    transform: scale(1);
    opacity: 0.6;
  }
  70%,
  100% {
    transform: scale(3);
    opacity: 0;
  }
}
@keyframes live-pulse {
  0%,
  100% {
    box-shadow: 0 0 0 3px rgba(255, 192, 0, 0.14);
  }
  50% {
    box-shadow: 0 0 0 6px rgba(255, 192, 0, 0.04);
  }
}
@keyframes shine {
  0% {
    transform: translateX(-170%) skewX(-20deg);
    opacity: 1;
  }
  100% {
    transform: translateX(320%) skewX(-20deg);
    opacity: 1;
  }
}

/* ---------- 功能详情 ---------- */
.page {
  background: var(--bg-canvas);
}
.feature-section {
  position: relative;
  display: grid;
  grid-template-columns: 360px 1fr;
  gap: 80px;
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  padding: 120px 40px;
  border-top: 1px solid var(--border);
  --mx: 50%;
  --my: 50%;
}
.feature-section::before {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(560px circle at var(--mx) var(--my), rgba(255, 192, 0, 0.045), transparent 45%);
  pointer-events: none;
  opacity: 0;
  transition: opacity 400ms var(--ease-productive);
}
.feature-section:hover::before {
  opacity: 1;
}
.section-head {
  position: sticky;
  top: 120px;
  align-self: start;
}
.section-title {
  margin: 20px 0 0;
  font-size: 34px;
  font-weight: 600;
  line-height: 1.25;
  letter-spacing: -0.01em;
  color: var(--text);
}
.section-lede {
  margin: 16px 0 0;
  font-size: 14px;
  line-height: 1.8;
  color: var(--text-dim);
}
.section-cta {
  margin-top: 28px;
}
.feature-list {
  display: flex;
  flex-direction: column;
}
.feat {
  position: relative;
  display: grid;
  grid-template-columns: 44px 44px 1fr;
  gap: 18px;
  align-items: start;
  padding: 26px 0;
  border-bottom: 1px solid var(--border);
  opacity: 0;
  transform: translateY(18px);
  transition: opacity 560ms var(--ease-productive), transform 560ms var(--ease-productive);
}
.feat::before {
  content: '';
  position: absolute;
  left: -20px;
  top: 50%;
  width: 2px;
  height: 0;
  border-radius: 2px;
  background: var(--gold);
  transform: translateY(-50%);
  transition: height 300ms var(--ease-productive);
}
.feat:hover::before {
  height: 62%;
}
.feat:first-child {
  border-top: 1px solid var(--border);
}
.feature-section.revealed .feat {
  opacity: 1;
  transform: translateY(0);
}
.feature-section.revealed .feat:nth-child(1) {
  transition-delay: 0ms;
}
.feature-section.revealed .feat:nth-child(2) {
  transition-delay: 80ms;
}
.feature-section.revealed .feat:nth-child(3) {
  transition-delay: 160ms;
}
.feature-section.revealed .feat:nth-child(4) {
  transition-delay: 240ms;
}
.feature-section.revealed .feat:nth-child(5) {
  transition-delay: 320ms;
}
.feature-section.revealed .feat:nth-child(6) {
  transition-delay: 400ms;
}
.feat-idx {
  font-size: 12px;
  color: var(--gold-deep);
  padding-top: 4px;
  transition: color var(--dur-hover) var(--ease-productive);
}
.feat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text-secondary);
  transition: border-color var(--dur-panel) var(--ease-productive),
    background-color var(--dur-panel) var(--ease-productive),
    color var(--dur-panel) var(--ease-productive);
}
.feat-title {
  margin: 0;
  font-size: 17px;
  font-weight: 500;
  color: var(--text);
  transition: color var(--dur-hover) var(--ease-productive);
}
.feat-desc {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--text-dim);
}
.feat:hover .feat-icon {
  border-color: var(--gold);
  background: rgba(255, 192, 0, 0.07);
  color: var(--gold);
}
.feat:hover .feat-title,
.feat:hover .feat-idx {
  color: var(--gold);
}

/* ---------- 响应式 ---------- */
@media (max-width: 960px) {
  .landing {
    padding: 0 24px;
    overflow: visible;
  }
  .frame {
    inset: 16px;
  }
  .host {
    display: none;
  }
  .hero {
    grid-template-columns: 1fr;
    gap: 40px;
    padding: 24px 0;
  }
  .headline {
    font-size: 44px;
  }
  .hero-visual {
    min-height: 420px;
  }
  .mesh {
    width: 150%;
    height: 150%;
  }
  .features {
    flex-wrap: wrap;
    height: auto;
    padding: 16px 0;
  }
  .feature {
    flex: 0 0 50%;
    padding: 8px 16px;
  }
  .feature:nth-child(3) {
    padding-left: 0;
    border-left: none;
  }
  .feature-section {
    grid-template-columns: 1fr;
    gap: 40px;
    padding: 72px 24px;
  }
  .section-head {
    position: static;
  }
  .section-title {
    font-size: 28px;
  }
}
</style>
