## Why

项目已有可交互的网站原型。以用户提供的 Figma 画板为准实现网站，让布局、组件和视觉细节可按同一设计验收。

## What Changes

- 读取 Figma 节点 `7:2`，记录画板尺寸、布局、文字、样式和导出资源。
- 用现有网站入口实现该画板，保留六平台榜单的既有交互。
- 在设计尺寸及窄视口验证网站。沿用项目中的示例快照演示榜单更新。

## Capabilities

### New Capabilities

- `hotspot-website`：以指定 Figma 画板实现热点榜单网站，含跨平台浏览和榜单交互。

### Modified Capabilities

无。

## Impact

网站入口为 `index.html`。共享层涉及 `app.js` 和 `styles.css`，修改时需要回归 `app.html`。平台真实数据接入、定时采集和原生 App 开发由独立变更承接。
