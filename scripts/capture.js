function captureScreen() {
  const round = number => Math.round(number * 100) / 100;
  const measure = rect => [rect.x, rect.y, rect.width, rect.height].map(round);
  const number = value => Number.parseFloat(value) || 0;
  const alpha = color => color !== "transparent" && color !== "rgba(0, 0, 0, 0)";
  const sides = ["Top", "Right", "Bottom", "Left"];
  const corners = ["TopLeft", "TopRight", "BottomRight", "BottomLeft"];
  const layerNames = {
    "sidebar": "侧栏", "topbar": "顶部工具栏", "hero": "热点摘要", "hero-art": "热度图形",
    "hero-rings": "背景等高环", "hero-bars": "热度柱形", "platform-grid": "平台卡片网格",
    "platform-tabs": "平台筛选", "topic-row": "榜单条目", "topic-button": "打开话题",
    "card-header": "平台标题", "list-panel": "排行榜", "bottom-nav": "底部导航",
    "detail-sheet": "话题详情", "detail-overlay": "详情遮罩", "app-header": "App 顶栏", "app-main": "App 内容",
  };

  function readText(value, bounds, style) {
    return {
      text: value, bounds, size: number(style.fontSize), weight: number(style.fontWeight),
      color: style.color, spacing: number(style.letterSpacing),
    };
  }

  function textRange(node, style, clip) {
    const value = node.textContent;
    const trimmed = value.trim();
    if (!trimmed) return [];
    const range = document.createRange();
    const start = value.indexOf(trimmed);
    range.setStart(node, start);
    range.setEnd(node, start + trimmed.length);
    const bounds = range.getBoundingClientRect();
    if (!bounds.width || !bounds.height) return [];
    if (style.textOverflow !== "ellipsis" || bounds.right <= clip.right + 1) {
      return [readText(trimmed.replace(/\s+/g, " "), measure(bounds), style)];
    }
    let end = start + trimmed.length;
    do {
      range.setEnd(node, --end);
    } while (end > start && range.getBoundingClientRect().right + number(style.fontSize) > clip.right);
    const text = trimmed.slice(0, end - start).trimEnd() + "…";
    return [readText(text, measure(range.getBoundingClientRect()), style)];
  }

  function readElement(element) {
    const style = getComputedStyle(element);
    const rect = element.getBoundingClientRect();
    if (style.display === "none" || style.visibility === "hidden" || !Number(style.opacity) || !rect.width || !rect.height) return null;
    if (rect.bottom <= 0 || rect.right <= 0 || rect.left >= innerWidth) return null;
    if (element.tagName === "svg") {
      return { svg: element.outerHTML.replaceAll("currentColor", style.color), bounds: measure(rect) };
    }
    if (element.tagName === "SELECT") return null;
    const children = [...element.childNodes].flatMap(node => {
      if (node.nodeType === Node.TEXT_NODE) return textRange(node, style, rect);
      if (node.nodeType !== Node.ELEMENT_NODE) return [];
      const child = readElement(node);
      return child ? [child] : [];
    });
    if (element.tagName === "INPUT") {
      const inputStyle = getComputedStyle(element, "::placeholder");
      const bounds = [rect.x + 2, rect.y + (rect.height - number(style.fontSize) * 1.17) / 2, rect.width, number(style.fontSize) * 1.17];
      children.push(readText(element.value || element.placeholder, bounds.map(round), inputStyle));
    }

    const result = {
      name: layerNames[element.classList[0]] ?? (element.classList[0] || element.tagName.toLowerCase()),
      bounds: measure(rect),
    };
    if (children.length) result.children = children;
    if (alpha(style.backgroundColor)) result.background = style.backgroundColor;
    if (style.backgroundImage.startsWith("linear-gradient")) result.gradient = style.backgroundImage;
    if (style.opacity !== "1") result.opacity = Number(style.opacity);
    const radii = corners.map(corner => style[`border${corner}Radius`]);
    if (radii.some(radius => number(radius))) result.radii = radii;
    const borders = sides.map(side => [number(style[`border${side}Width`]), style[`border${side}Color`]]);
    if (borders.some(([width]) => width)) result.borders = borders;
    if (style.overflowX === "hidden" || style.overflowX === "clip") result.clip = true;
    if (element.dataset.action) result.link = [element.dataset.action, element.dataset.value];
    return result.children || result.background || result.gradient || result.borders || result.link ? result : null;
  }
  return {
    width: innerWidth, height: innerHeight,
    tree: readElement(document.querySelector(".app-shell, .site-shell")),
  };
}
