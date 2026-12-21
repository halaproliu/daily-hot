// This source is bundled after the screen data by build-figma.cjs.
const fallbackLatin = { family: "Inter", style: "Regular" };

function parseColor(value) {
  const [red, green, blue, alpha = 1] = value.match(/[\d.]+/g).map(Number);
  return { r: red / 255, g: green / 255, b: blue / 255, a: alpha };
}
function solid(value) {
  const { r, g, b, a } = parseColor(value);
  return { type: "SOLID", color: { r, g, b }, opacity: a };
}
function fillGradient(value) {
  const stops = [...value.matchAll(/(rgba?\([^)]+\))(?:\s+(\d+)%)?/g)];
  const angle = (Number(value.match(/([\d.]+)deg/)?.[1]) || 180) * Math.PI / 180;
  const dx = Math.sin(angle);
  const dy = -Math.cos(angle);
  return {
    type: "GRADIENT_LINEAR",
    gradientTransform: [[dx, dy, (1 - dx - dy) / 2], [-dy, dx, (1 + dy - dx) / 2]],
    gradientStops: stops.map((match, index) => ({
      position: match[2] === undefined ? index / (stops.length - 1) : Number(match[2]) / 100,
      color: parseColor(match[1]),
    })),
  };
}
function place(node, parent, x, y) {
  parent.appendChild(node);
  node.x = x;
  node.y = y;
}
function rect(parent, x, y, width, height, color) {
  const node = figma.createRectangle();
  node.name = "分隔线";
  node.resize(Math.max(.01, width), Math.max(.01, height));
  node.fills = [solid(color)];
  place(node, parent, x, y);
}
function applyBox(node, data) {
  node.fills = data.gradient ? [fillGradient(data.gradient)] : data.background ? [solid(data.background)] : [];
  node.opacity = data.opacity ?? 1;
  const [, , width, height] = data.bounds;
  if (data.radii) {
    const values = data.radii.map(value => value.endsWith("%")
      ? Math.min(width, height) * parseFloat(value) / 100
      : parseFloat(value)
    );
    [node.topLeftRadius, node.topRightRadius, node.bottomRightRadius, node.bottomLeftRadius] = values;
  }
  if (data.borders) {
    const [[top, t], [right, r], [bottom, b], [left, l]] = data.borders;
    if (top && top === right && top === bottom && top === left && t === r && t === b && t === l) {
      node.strokes = [solid(t)];
      node.strokeWeight = top;
      node.strokeAlign = "INSIDE";
    } else {
      if (top) rect(node, 0, 0, width, top, t);
      if (right) rect(node, width - right, 0, right, height, r);
      if (bottom) rect(node, 0, height - bottom, width, bottom, b);
      if (left) rect(node, 0, 0, left, height, l);
    }
  }
  node.clipsContent = data.clip || false;
}

async function fontsForDesign() {
  const available = (await figma.listAvailableFontsAsync()).map(font => font.fontName);
  const get = (families, styles) => families.flatMap(family =>
    styles.map(style => available.find(font => font.family === family && font.style === style))
  ).find(Boolean);
  const locals = ["PingFang SC", "Noto Sans SC", "Noto Sans CJK SC", "Microsoft YaHei", "Source Han Sans SC", "Arial Unicode MS"];
  const families = [locals, ["Inter", "Arial"]];
  const fontSets = families.map(family => ({
    normal: get(family, ["Regular", "Normal", "Book"]) || fallbackLatin,
    medium: get(family, ["Medium", "Regular", "Normal", "Book"]) || fallbackLatin,
    bold: get(family, ["Semibold", "Semi Bold", "SemiBold", "Bold", "Medium", "Regular", "Normal"]) || fallbackLatin,
  }));
  for (const font of new Set(fontSets.flatMap(set => Object.values(set)))) await figma.loadFontAsync(font);
  return fontSets;
}

function addLayer(data, context, parent, px, py) {
  const [x, y, width, height] = data.bounds;
  if (data.text !== undefined) {
    const node = figma.createText();
    const set = context.fonts[Number(!/[\u3000-\u9fff\uff00-\uffef]/.test(data.text))];
    node.fontName = data.weight >= 650 ? set.bold : data.weight >= 550 ? set.medium : set.normal;
    node.name = data.text;
    node.fontSize = data.size;
    node.letterSpacing = { value: data.spacing, unit: "PIXELS" };
    node.lineHeight = { value: height, unit: "PIXELS" };
    node.characters = data.text;
    node.textAutoResize = "WIDTH_AND_HEIGHT";
    node.fills = [solid(data.color)];
    place(node, parent, x - px, y - py);
    return node;
  }
  if (data.svg) {
    const node = figma.createNodeFromSvg(data.svg);
    node.name = "图标";
    place(node, parent, x - px, y - py);
    return node;
  }
  if (data.name.startsWith("ring-")) {
    const ring = figma.createEllipse();
    ring.name = "等高环";
    ring.resize(width, height);
    ring.fills = [];
    ring.strokes = [solid(data.borders[0][1])];
    ring.strokeWeight = data.borders[0][0];
    ring.strokeAlign = "INSIDE";
    place(ring, parent, x - px, y - py);
    return ring;
  }
  const node = figma.createFrame();
  node.name = data.name;
  node.resize(width, Math.max(.01, data.name === "App 内容" ? context.navTop - y : height));
  place(node, parent, x - px, y - py);
  applyBox(node, data);
  if (data.name === "App 内容") {
    node.clipsContent = true;
    node.overflowDirection = "VERTICAL_SCROLLING";
  }
  if (data.link) context.links.push({ node, link: data.link, context });
  for (const child of data.children || []) addLayer(child, context, node, x, y);
  return node;
}

function destination(screen, [action, value]) {
  if (action === "view") return value;
  if (action === "source") return value || "today";
  if (action === "topic" && value === "douyin:0") return "detail";
  if (action === "dismiss" && screen.id === "detail") return "back";
  if (action === "snapshot") return value === "2026-12-18" ? "previous" : value === "2026-12-19" ? "today" : null;
  return null;
}

async function importDesign() {
  const fonts = await fontsForDesign();
  const opened = [];
  for (const mode of ["web", "app"]) {
    const series = screens.filter(screen => screen.mode === mode);
    const page = figma.createPage();
    page.name = `热浪 · ${series[0].modeLabel}`;
    await figma.setCurrentPageAsync(page);
    const frames = new Map();
    const links = [];
    const columns = mode === "web" ? 3 : 4;
    series.forEach((screen, index) => {
      const frame = figma.createFrame();
      frame.name = `${String(index + 1).padStart(2, "0")} · ${screen.title}`;
      frame.resize(screen.width, screen.height);
      frame.x = (index % columns) * (screen.width + 72);
      frame.y = Math.floor(index / columns) * (screen.height + 86);
      frame.fills = [solid(screen.tree.background || "rgb(247, 247, 252)")];
      frame.clipsContent = true;
      frames.set(screen.id, frame);
      const navTop = screen.tree.children.find(child => child.name === "底部导航")?.bounds[1];
      const context = { fonts, links, screen, navTop };
      for (const child of screen.tree.children) addLayer(child, context, frame, 0, 0);
    });

    for (const { node, link, context } of links) {
      const target = destination(context.screen, link);
      if (!target || target === context.screen.id) continue;
      const frame = frames.get(target);
      const action = target === "back" ? { type: "BACK" } : frame && {
        type: "NODE", destinationId: frame.id, navigation: "NAVIGATE", transition: null,
      };
      if (action) await node.setReactionsAsync([{ trigger: { type: "ON_CLICK" }, actions: [action] }]);
    }
    const home = frames.get("today");
    page.flowStartingPoints = [{ nodeId: home.id, name: `${series[0].modeLabel}今日热点` }];
    opened.push({ page, home });
  }
  await figma.setCurrentPageAsync(opened[0].page);
  opened[0].page.selection = [opened[0].home];
  figma.viewport.scrollAndZoomIntoView([opened[0].home]);
  figma.closePlugin(`已生成网站和 App，共 ${screens.length} 个可编辑画板。`);
}

importDesign().catch(error => {
  console.error(error);
  figma.closePlugin(`生成中断：${error.message}`);
});
