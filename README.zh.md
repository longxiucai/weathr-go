# weathr-go

一个带有 ASCII 动画的终端天气应用，基于实时天气数据驱动。本项目是 [Veirt/weathr](https://github.com/Veirt/weathr) Rust 版本的 **Go 语言重写**。

## 演示

<p align="center">
  <a href="https://github.com/longxiucai/weathr-go/blob/main/docs/demo.mp4">
    <img src="docs/output.gif" alt="weathr-go 演示" width="600">
  </a>
</p>

> 点击上方图片观看演示视频。

## 功能特性

- **实时天气数据**：从 Open-Meteo API 获取
- **增强的 ASCII 艺术动画**：根据天气状况显示不同视觉效果
  - 根据云量动态调整太阳大小和亮度
  - 智能云层系统（密度、颜色、移动）
  - 降雨强度可视化（毛毛雨 → 暴风雨）
  - 雪花粒子风场效果
  - 雾气密度层次
  - 闪电和雷声效果
  - 夜间闪烁的星星
  - 夜景萤火虫
  - 落叶动画（下雨/下雪/雷暴时自动隐藏）
  - 程序化地面纹理（草丛、花朵、泥土，昼夜变化）
- **昼夜循环**：太阳和月亮
- **终端窗口自适应**：动态响应窗口大小变化
- **自动定位检测**：通过 IP 地址
- **可配置单位**：公制/英制
- **多语言支持**：通过配置文件或命令行切换语言
- **风速风向覆盖**：通过命令行参数配置
- **终端界面**：TUI

## 天气状况

### 晴朗天空
- `clear` - 晴朗天空，明亮的太阳
- `partly-cloudy` - 多云，太阳适中
- `cloudy` - 阴天，太阳暗淡
- `overcast` - 厚云，几乎看不到太阳

### 降水
- `fog` - 雾天
- `drizzle` - 小雨
- `rain` - 中雨
- `freezing-rain` - 冻雨
- `rain-showers` - 阵雨

### 雪
- `snow` - 大雪
- `snow-grains` - 雪粒
- `snow-showers` - 阵雪

### 风暴
- `thunderstorm` - 雷暴（带闪电）
- `thunderstorm-hail` - 雷暴冰雹

## 安装

### 从源码构建

```bash
git clone https://github.com/longxiucai/weathr-go.git
cd weathr-go
make build        # 或: go build -o weathr-go .
```

### 安装依赖

```bash
go mod download
```

## 配置

配置文件位置取决于操作系统：

- **Linux**: `~/.config/weathr-go/config.toml`（或 `$XDG_CONFIG_HOME/weathr-go/config.toml`）
- **macOS**: `~/Library/Application Support/weathr-go/config.toml`
- **Windows**: `%APPDATA%\weathr-go\config.toml`

### 示例 config.toml

```toml
# 隐藏 HUD（抬头显示器）中的天气详情
hide_hud = false

# 静默运行，不显示启动信息（错误仍会显示）
silent = false

# 显示语言："auto"、"zh"、"en"等
language = "auto"

[location]
# 位置坐标（如果 auto = true 则被覆盖）
latitude = 52.5200
longitude = 13.4050

# 通过 IP 自动检测位置（如果配置缺失默认为 true）
auto = false

# 在 UI 中隐藏位置名称
hide = false

# 在 HUD 中显示位置的方式："coordinates" | "city" | "mixed"
display = "mixed"

# 城市名称解析语言
city_name_language = "auto"

[units]
# 温度单位："celsius" 或 "fahrenheit"
temperature = "celsius"

# 风速单位："kmh"、"ms"、"mph" 或 "kn"
wind_speed = "kmh"

# 降水量单位："mm" 或 "inch"
precipitation = "mm"
```

## 使用

运行实时天气：

```bash
./weathr-go
```

### 命令行选项

模拟天气状况进行测试：

```bash
# 晴朗天空
./weathr-go -s clear

# 多云
./weathr-go -s partly-cloudy

# 阴天
./weathr-go -s overcast

# 雨（强度取决于状况）
./weathr-go -s drizzle     # 小雨
./weathr-go -s rain        # 中雨
./weathr-go -s rain-showers # 阵雨

# 雪（保留风场效果！）
./weathr-go -s snow        # 大雪
./weathr-go -s snow-grains # 雪粒

# 雾
./weathr-go -s fog

# 雷暴
./weathr-go -s thunderstorm
./weathr-go -s thunderstorm-hail

# 夜间模式
./weathr-go -s clear -n    # 晴朗夜晚（带月亮和星星）
./weathr-go -s snow -n     # 雪夜
./weathr-go -s overcast -n # 阴天夜晚

# 额外效果
./weathr-go -s clear -l    # 落叶（下雨/下雪/雷暴时自动隐藏）
./weathr-go -s cloudy -n -l # 阴天夜晚加落叶

# 组合选项
./weathr-go -s thunderstorm -n --hide-hud
```

### 随机天气

循环随机天气状况进行测试：

```bash
./weathr-go --random-weather
```

### 刷新间隔

设置自定义天气数据刷新间隔：

```bash
# 每 60 秒刷新一次
./weathr-go --refresh 60

# 默认：300 秒（5 分钟）
./weathr-go --refresh 300
```

### 覆盖配置

```bash
# 使用英制单位（°F, mph, inch）
./weathr-go --imperial

# 使用公制单位（°C, km/h, mm）- 默认
./weathr-go --metric

# 通过 IP 自动检测位置
./weathr-go --auto-location

# 隐藏位置坐标
./weathr-go --hide-location

# 隐藏状态 HUD
./weathr-go --hide-hud

# 静默运行（抑制非错误输出）
./weathr-go --silent

# 组合标志
./weathr-go --imperial --auto-location
```

### 风速风向覆盖

通过命令行覆盖风速和方向（对测试动画很有用）：

```bash
# 覆盖风速（km/h）
./weathr-go --wind-speed 25.5

# 覆盖风向（度数：0=北，90=东，180=南，270=西）
./weathr-go --wind-direction 180

# 同时覆盖
./weathr-go --wind-speed 30 --wind-direction 225

# 使用天气数据的风（默认，设为 -1）
./weathr-go --wind-speed -1 --wind-direction -1
```

### 语言切换

通过命令行或配置文件切换显示语言：

```bash
# 通过 CLI 设置语言
./weathr-go --language zh    # 中文
./weathr-go --language en    # 英文
./weathr-go --language auto  # 跟随系统 LANG

# 或在 config.toml 中设置
language = "zh"
```

### 键盘控制

- `q` 或 `Q` - 退出
- `p` 或 `P` - 暂停 / 继续
- `r` 或 `R` - 刷新天气数据

### Shell 补全

为 bash、zsh、fish、powershell 或 elvish 生成 shell 补全：

```bash
./weathr-go --completions bash
./weathr-go --completions zsh
./weathr-go --completions fish
./weathr-go --completions powershell
./weathr-go --completions elvish
```

## 项目结构

```
.
├── weathr-go.go            # 应用程序入口
├── Makefile                # 构建自动化
├── pkg/
│   ├── app/                # 主应用程序逻辑（运行循环、窗口缩放、输入处理）
│   ├── cli/                # CLI 参数解析（pflag）
│   ├── config/             # 配置管理
│   ├── weather/            # 天气数据提供者和缓存
│   │   ├── client.go       # API 客户端（含缓存）
│   │   ├── provider.go     # 提供者接口（Open-Meteo）
│   │   └── mock.go         # 测试用模拟提供者
│   ├── geolocation/        # 位置检测和地理编码
│   ├── render/             # 终端渲染引擎（双缓冲）
│   ├── animation/          # 动画系统
│   │   ├── manager.go      # 动画编排器
│   │   ├── rain.go         # 雨（强度分级 + 水花）
│   │   ├── snow.go         # 雪花（风场效果）
│   │   ├── thunderstorm.go # 闪电状态机 + 屏幕闪光
│   │   ├── cloud.go        # 云（5 种形状，风力驱动）
│   │   ├── celestial.go    # 星星、月亮、太阳、流星
│   │   ├── fireflies.go    # 萤火虫（温暖夜晚）
│   │   ├── fog.go          # 雾气
│   │   ├── leaves.go       # 落叶
│   │   ├── wind.go         # Perlin 风场
│   │   └── types.go        # 粒子结构定义
│   ├── scene/              # 场景渲染（天空、地面、建筑、树木）
│   └── types/              # 共享类型、天气状况、国际化
├── go.mod                  # Go 模块定义
└── README.md               # 本文件
```
## 依赖

- [pflag](https://github.com/spf13/pflag) - CLI 标志解析
- [toml](https://github.com/BurntSushi/toml) - TOML 配置解析
- [term](https://golang.org/x/term) - 终端工具

## 隐私

### 位置检测

当使用配置中的 `auto = true` 或 `--auto-location` 标志时，应用程序会向 `ipinfo.io` 发送请求，根据您的 IP 地址检测大致位置。

这是可选的。您可以在配置文件中禁用自动位置检测并手动指定坐标，以避免外部 API 调用。

## 许可证

GPL-3.0-or-later

## 致谢

### 原始项目

本项目是 [Veirt/weathr](https://github.com/Veirt/weathr) 的 Go 语言重写版本，原版是基于 Rust 的终端天气应用。

### 天气数据

天气数据由 [Open-Meteo.com](https://open-meteo.com/) 提供，采用 [CC BY 4.0 许可证](https://creativecommons.org/licenses/by/4.0/)。

### 地理编码

城市名称解析由 [Nominatim](https://nominatim.openstreetmap.org/)（OpenStreetMap）提供支持。数据 © [OpenStreetMap 贡献者](https://www.openstreetmap.org/copyright)，采用 [ODbL](https://opendatacommons.org/licenses/odbl/) 许可证。

### ASCII 艺术

- **来源**: https://www.asciiart.eu/
- **House**: Joan G. Stark
- **Airplane**: Joan G. Stark
- **Sun**: Hayley Jane Wakenshaw (Flump)
- **Moon**: Joan G. Stark

*注：如果有任何 ASCII 艺术未署名或署名错误，它属于原作者。*
