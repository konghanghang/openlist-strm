// 映射颜色色板：按映射 ID 顺序分配，前 8 个映射颜色互不相同
// hue 用于色条、色块、运行柱；text 为同色相加深版本，用作文字时在白底与 soft 底上对比度 ≥ 4.5
const PALETTE = [
  { hue: '#0F9D8A', soft: '#E3F5F2', text: '#0C7A6B' }, // 青绿
  { hue: '#7A5AF8', soft: '#EFEBFE', text: '#6A46F7' }, // 紫
  { hue: '#D9850F', soft: '#FCF2E2', text: '#9D600B' }, // 琥珀
  { hue: '#D9467A', soft: '#FBE8EF', text: '#C62960' }, // 玫红
  { hue: '#2F8FE0', soft: '#E6F1FC', text: '#1B6EB4' }, // 天蓝
  { hue: '#4E9A2F', soft: '#EAF4E4', text: '#3D7925' }, // 草绿
  { hue: '#C2551F', soft: '#FBEDE5', text: '#B04D1C' }, // 赭红
  { hue: '#1A9BB0', soft: '#E2F4F7', text: '#147686' }  // 湖蓝
]

const NEUTRAL = { hue: '#9AA3AF', soft: '#F1F2F5', text: '#676F7E' }

// 返回可直接绑定到 :style 的 CSS 变量；id 为空（如映射已删除）时返回中性灰
export const mappingColorVars = (id) => {
  const c = id ? PALETTE[(id - 1) % PALETTE.length] : NEUTRAL
  return { '--hue': c.hue, '--hue-soft': c.soft, '--hue-text': c.text }
}
