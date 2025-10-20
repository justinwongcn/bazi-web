# 在线排八字（tyme4go + Go template）

使用 Go 语言与 [tyme4go](https://github.com/6tail/tyme4go) 实现的简易网页版排八字项目，前端采用 Go 原生的 html/template 渲染。

功能：
- 输入公历出生日期与时间，计算四柱八字（年、月、日、时）
- 展示每柱的天干、地支
- 展示胎元、胎息、纳音、命宫、身宫等信息
- 显示对应农历日期、星座

## 本地运行

1. 安装 Go 1.19+（建议 1.20+）
2. 克隆本项目后在项目根目录执行：

```bash
# 首次拉取依赖（可选）
go mod tidy

# 启动服务
 go run ./cmd/server
```

服务默认监听在 `http://localhost:8080`。

可通过环境变量 `PORT` 修改端口：

```bash
PORT=3000 go run ./cmd/server
```

## 目录结构

- `cmd/server/main.go` Web 服务入口
- `templates/` 页面模板（Go template）
- `static/` 样式与静态资源

## 说明

- 时区默认使用 `Asia/Shanghai`，可在页面中下拉选择其他常用时区。输入的年月日时分会按所选时区解释。
- tyme4go 的 API 示例可参考其官方文档与 README，本项目主要使用以下接口：
  - `tyme.SolarTime{}.FromYmdHms(...)`
  - `solarTime.GetLunarHour().GetEightChar()`
  - `EightChar.GetYear()/GetMonth()/GetDay()/GetHour()` 及其 `GetHeavenStem()/GetEarthBranch()`
  - `EightChar.GetFetalOrigin()/GetFetalBreath()/GetOwnSign()/GetBodySign()`
  - `SolarDay.GetConstellation()`、`SolarDay.GetLunarDay()`

## 致谢

- [6tail/tyme4go](https://github.com/6tail/tyme4go)
