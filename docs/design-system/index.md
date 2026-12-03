# 前端设计规范

OpenList-STRM 前端的视觉与工程基线。本文件是当前代码的事实快照——出现冲突时以 `web/src/` 实际实现为准，并同步回这里。

适用范围：

- Stack：Vue 3 + Vite + Element Plus + Vue Router
- 范围：`web/` 目录下所有页面、组件、样式
- 不在本规范覆盖：后端接口形态、CI/CD、部署

## 1. 设计语言：「片库」

### 1.1 风格基调

浅色、克制、颜色带含义。界面是部署在 NAS 上的运维工具，核心数据是「源路径 → 目标路径」的映射和任务计数，视觉服务于读路径、看状态。

关键特征：

- 浅灰底 `--bg` + 白色面板 `--panel`，细边框分隔，不用阴影、毛玻璃和渐变铺底
- **映射颜色**是唯一的「多彩」来源：每个映射有固定颜色，在侧边栏媒体库、映射行、投射线、运行柱、任务记录里保持一致
- 品牌色靛蓝 `--brand` 只用于导航选中和主操作，不与映射颜色抢视线
- 标志元素：三根高低不同的色条（映射色板前三色），用于侧边栏品牌与登录页

### 1.2 设计原则

1. **颜色即信息**：颜色要么表示「属于哪个映射」，要么表示状态（成功 / 警告 / 失败），不做装饰。
2. **少即是多**：面向用户的页面默认禁止堆解释性文案。能用标题、标签、按钮文案讲清楚的，不额外补设计者视角说明。
3. **一致性 > 局部巧思**：同一组件在不同页面表现一致，特例必须有清楚的理由。
4. **变量唯一来源**：所有颜色经 CSS 变量；写死色值视为缺陷（映射色板与标志色条除外，它们集中定义）。
5. **改一处全局生效**：跨页面的 Element Plus 覆盖只写在 `web/src/styles/element-plus-theme.css`。

## 2. 色彩系统

### 2.1 基础变量

定义在 `element-plus-theme.css` 的 `:root`：

| 变量 | 值 | 用途 |
|------|----|------|
| `--bg` | `#F5F6FA` | 页面底色 |
| `--panel` | `#FFFFFF` | 面板、表格、侧边栏 |
| `--panel-subtle` | `#FAFBFC` | 悬停底色 |
| `--line` | `#E4E7EE` | 边框、分隔线 |
| `--text` | `#1C2430` | 主文本 |
| `--muted` | `#676F7E` | 次要文本、标签、提示 |
| `--brand` / `--brand-soft` | `#3E54D3` / `#ECEFFC` | 导航选中、主按钮、运行中 |
| `--ok` / `--ok-soft` | `#177A52` / `#E4F5EC` | 成功、生成数 |
| `--warn` / `--warn-soft` | `#975F0B` / `#FCF1DE` | 部分失败、警告 |
| `--bad` / `--bad-soft` | `#C0372D` / `#FBE9E7` | 失败、清理数、删除 |

Element Plus 通过 `--el-color-*`、`--el-text-color-*`、`--el-border-color*` 等变量对齐上述颜色，组件不再逐个写覆盖。

### 2.2 映射颜色

定义在 `web/src/utils/mappingColor.js`，8 色色板按映射 ID 顺序分配（前 8 个映射颜色互不相同）：

| 序号 | 颜色 | hue（色条、色块、运行柱） | soft（底色） | text（文字） |
|------|------|-----|------|------|
| 1 | 青绿 | `#0F9D8A` | `#E3F5F2` | `#0C7A6B` |
| 2 | 紫 | `#7A5AF8` | `#EFEBFE` | `#6A46F7` |
| 3 | 琥珀 | `#D9850F` | `#FCF2E2` | `#9D600B` |
| 4 | 玫红 | `#D9467A` | `#FBE8EF` | `#C62960` |
| 5 | 天蓝 | `#2F8FE0` | `#E6F1FC` | `#1B6EB4` |
| 6 | 草绿 | `#4E9A2F` | `#EAF4E4` | `#3D7925` |
| 7 | 赭红 | `#C2551F` | `#FBEDE5` | `#B04D1C` |
| 8 | 湖蓝 | `#1A9BB0` | `#E2F4F7` | `#147686` |

使用方式：`mappingColorVars(id)` 返回 `{ '--hue', '--hue-soft', '--hue-text' }`，绑定到元素 `:style`。色条、色块、运行柱用 `var(--hue)`，**文字一律用 `var(--hue-text)`**。任务记录只有映射名，用 `stores/mappings.js` 的 `colorByName(name)`；映射已删除时返回中性灰。停用的映射整体降为 `--muted` / `--line`。

### 2.3 使用约束

- 状态色只用于标签、计数、运行柱失败态，不泛化到结构。
- 映射颜色只用于标识映射本身（名称、色条、目标路径、投射线、运行柱），不用于按钮。
- 透明叠加用 `rgba(var(--brand-rgb), x)`，不预先在变量里指定透明度。

## 3. 字体

使用系统字体栈，不引入网络或打包字体：

| 变量 | 用途 |
|------|------|
| `--font` | 界面全部文字（`-apple-system`、`Segoe UI`、`PingFang SC`、`Microsoft YaHei` 等） |
| `--mono` | 路径、扩展名、Cron 表达式、任务 ID、错误信息 |

数字统计使用 `font-variant-numeric: tabular-nums`，保证列对齐。

字号：页面标题 20px（窄屏 18px）、区块标题 15px、正文 14px、表格 13px、辅助信息 12px。

## 4. 间距、圆角

- 圆角：面板 / 卡片 / 对话框 `--radius-lg` 10px；按钮、输入 `--radius` 6px；标签为胶囊形（999px），与方角按钮区分。
- 不使用阴影；层级靠边框与底色区分。
- 内容区内边距 28px（窄屏 12px），区块间距 24px。

## 5. 布局与响应式

- 外框：左侧固定侧边栏（208px）+ 内容区。侧边栏含品牌、主导航（仪表盘 / 映射配置 / 任务）与「媒体库」列表。
- 窄屏（≤768px，`useNarrow()`）：侧边栏收为 60px 只显示图标并隐藏媒体库；映射行改为两行（名称 + 操作 / 路径），隐藏运行柱；对话框宽度 `min(600px, 92vw)`，表单标签上置；分页器精简。
- 登录页（`meta.public`）不渲染外框。

## 6. 组件规范

### 6.1 映射行（Configs）

`4px 色条 | 名称 + 模式与计划 | 源路径 → 目标路径 + 扩展名 | 运行柱 | 操作`。

- 名称用映射颜色；计划用 `utils/cron.js` 的 `describeCron` 转成可读文字。
- 目标路径用映射颜色 + `--hue-soft` 着底；中间投射线为渐变线 + 箭头。
- 扩展名行显示媒体扩展名、`下载 …`（直接下载扩展名，映射颜色）与 STRM 模式（路径 / 直链）。

### 6.2 运行柱（`components/RunBars.vue`）

最近 7 次运行，按时间正序；柱高按本组最大变化量（生成 + 下载 + 清理）归一，最低 15%；失败或部分失败为 `--bad`，运行中半透明；悬停显示时间、状态、变化数。数据来自 `GET /api/configs` 的 `recent_runs`。

### 6.3 读数条（Dashboard）

四项读数合并为一条横向面板，项间用竖线分隔，不做独立卡片。可跳转的读数整块为链接，悬停浅底。

### 6.4 文件统计（`components/TaskFileStats.vue`）

行内文字：`+生成`（成功色）、`↓ 下载`（品牌色）、`跳过 N`（弱文本）、`清理 N`（失败色）。生成数始终显示，其余为 0 时省略；每项悬停说明含义。

### 6.5 按钮

- `primary`（品牌色实底）只给页面主操作（全部生成、登录、保存）。
- 其余用默认按钮；行内次要操作折叠进「更多」下拉，删除项用 `divided` + `action-delete` 标红。
- 不加悬停位移、缩放和渐变。

### 6.6 表格

- 外包一层白色面板（`.panel`），表头白底、弱文本、12px。
- 关键列 `min-width`，状态 / 模式等固定列锁 `width`。
- 行可点击时整行 `cursor: pointer` 并绑定 `@row-click`；悬停行左侧显示 3px 品牌色指示条。
- 必须提供 `#empty` 插槽的 `el-empty`。

### 6.7 标签

胶囊形、无边框。任务状态：运行中 `primary`、已完成 `success`、部分失败 `warning`（完成但有错误）、失败 `danger`。逻辑集中在 `utils/task.js` 的 `taskStatus`。

### 6.8 空状态

统一用 `el-empty`，`description` ≤8 字（「暂无配置」「暂无任务记录」）。需要引导操作时放按钮，不写引导文案。

### 6.9 加载与反馈

| 场景 | 反馈方式 |
|------|----------|
| 列表首次加载 | `v-loading` |
| 自动刷新（有运行中任务时每 3 秒，`useAutoRefresh`） | 静默，不显示遮罩、不弹错 |
| 异步操作按钮 | `:loading` |
| 操作成功 | `ElMessage.success(具体结果)` |
| 操作失败 | `ElMessage.error(\`xxx 失败：${error.message}\`)` |

错误信息必须透出后端真实原因。axios 响应拦截器已把后端 `{error: ...}` 标准化到 `error.message`。

## 7. 动效

- 不做入场动画、悬停位移或缩放；只保留 Element Plus 自带的展开 / 弹出过渡。
- `prefers-reduced-motion: reduce` 时关闭动画与过渡。**禁止**全局写 `transform: none !important`：Element Plus 弹出层用 transform 定位，会导致下拉、提示错位。

## 8. 可访问性

- 键盘焦点：按钮、导航链接 `:focus-visible` 显示 2px 品牌色描边。
- 状态不只靠颜色区分：标签有文字，运行柱有悬停说明，停用映射在名称旁显示「已停用」。
- 文本对比度：`--text`、`--muted`、`--brand`、语义色及映射 `text` 色在 `--panel`、`--bg`（映射色另含其 `soft` 底）上均 ≥ 4.5，满足 WCAG AA。
- 非文字元素：映射 `hue` 色在白底上约 2.9～4.5，其中琥珀 `#D9850F` 低于 3:1；它们只用于色条、色块、运行柱，配合名称文字与悬停说明，不单独承载信息。

## 9. 工程约束

### 9.1 公共样式 vs scoped 样式

- `element-plus-theme.css`：`:root` 变量、Element Plus 变量对齐、跨页组件覆盖（卡片、表格、标签、对话框、焦点、减少动效）。不带 `:deep`。
- 页面 scoped：页面独有布局（映射行、读数条、媒体库卡片）。

### 9.2 按需引入与分包

- Element Plus 组件与 `v-loading` 指令由 `unplugin-vue-components` 按需引入（含样式），禁止回退到 `app.use(ElementPlus)` 整包注册。
- 图标在各文件内从 `@element-plus/icons-vue` 显式引入，不做全局注册。
- 只通过 JS 调用的组件（`ElMessage`、`ElMessageBox`）样式在 `main.js` 手动引入；新增此类调用时同步补样式。
- 页面路由一律懒加载（`() => import(...)`），构建不应出现超过 500 kB 的 chunk 警告。
- 主题变量写在 `html:root`，优先级高于 Element Plus 的 `:root`，避免按需加载的组件样式后插入时覆盖。

### 9.3 :deep 与 Teleport

- scoped 无法穿透 Element Plus 内部 DOM 时用 `:deep(.el-xxx)`；所有页都需要的覆盖应搬去公共样式。
- Teleport 出去的弹出层（`el-dropdown`、`el-tooltip`）`:deep` 不生效，用同文件内非 scoped `<style>` 块或 `popper-class`。

### 9.4 Element Plus 选择器优先级

Element Plus 内部用 `.el-table .el-table__cell`（0,2,0），覆盖时写 `.el-table td.el-table__cell` 这类更具体的选择器；能用 `--el-*` 变量解决的优先用变量。

## 10. 反模式清单

### 视觉层

- ❌ 毛玻璃、渐变背景、24px 大圆角、悬停浮起 → ✅ 白面板 + 细边框 + 10px 圆角，无悬停位移
- ❌ 用多套主题色做「多彩」 → ✅ 颜色承载映射身份，品牌色固定
- ❌ 映射颜色用在按钮或无关装饰上 → ✅ 只标识映射本身
- ❌ 操作区堆多个彩色按钮 → ✅ 主操作 + 「更多」下拉
- ❌ 可点击外观但没有点击行为（如 `cursor: pointer` 无 handler）→ ✅ 二者一致
- ❌ 空状态写「请点击右上角……」 → ✅ 简短描述 + 按钮

### 样式层

- ❌ 硬编码 `#909399` 等色值 → ✅ `var(--muted)` 等变量
- ❌ 每页重复写卡片 / 表格 `:deep` 样式 → ✅ 统一在公共样式
- ❌ reduced-motion 里全局清除 transform → ✅ 只关动画与过渡

### 行为层

- ❌ catch 里写死「xxx 失败」吞掉后端 message → ✅ 拼 `${error.message}`
- ❌ Cron 预览前端硬算 → ✅ 调 `POST /api/cron/preview`
- ❌ 在登录页或路由解析前请求业务接口 → ✅ 路由解析到非公开页面后再加载

## 11. 引用与索引

- 公共样式与变量：`web/src/styles/element-plus-theme.css`
- 映射颜色：`web/src/utils/mappingColor.js`、`web/src/stores/mappings.js`
- 任务展示工具：`web/src/utils/task.js`、`web/src/utils/cron.js`
- 公共组件：`web/src/components/{RunBars,TaskFileStats,ApiTokenSetting}.vue`
- 外框与导航：`web/src/App.vue`
- 页面：`web/src/views/{Dashboard,Configs,Tasks,Login}.vue`

相关文档：

- [系统架构](../system-architecture.md) —— 后端实现与前后端契约
- [开发指南](../development-guide.md) —— 阅读路径与最小验证
- [PRD](../PRD.md) —— 产品需求与功能边界

修改本文件时，必须同步修改相关代码或反过来——文档与代码不允许长期不一致。
