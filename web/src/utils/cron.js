// 把常见的 6 字段 cron 表达式转成可读文字，无法识别时原样返回
const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
const isNum = (v) => /^\d+$/.test(v)
const pad = (v) => String(v).padStart(2, '0')

export const describeCron = (expr) => {
  if (!expr) return '未设置定时'
  const parts = expr.trim().split(/\s+/)
  if (parts.length !== 6) return expr
  const [sec, min, hour, day, month, week] = parts
  if (sec !== '0' || month !== '*') return expr

  if (/^\*\/\d+$/.test(min) && hour === '*' && day === '*' && week === '*') return `每 ${min.slice(2)} 分钟`
  if (!isNum(min)) return expr
  if (hour === '*' && day === '*' && week === '*') return `每小时第 ${min} 分`
  if (!isNum(hour)) return expr
  const time = `${pad(hour)}:${pad(min)}`
  if (day === '*' && week === '*') return `每天 ${time}`
  if (day === '*' && isNum(week) && Number(week) <= 6) return `每${WEEKDAYS[Number(week)]} ${time}`
  if (week === '*' && isNum(day)) return `每月 ${day} 日 ${time}`
  return expr
}
