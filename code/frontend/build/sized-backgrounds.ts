// A phone is sent a phone-sized copy of a picture the stylesheet draws as a
// background (picture-sizes.sh makes the copies, src/lib/sizes.ts names them).
const RULE = /([^{}@;]+)\{[^{}]*?background(?:-image)?:\s*url\((["']?)(\/images\/[^"')]+)\.(?:webp|jpe?g|png)\2\)[^{}]*\}/gi;

export function sizedBackgrounds(css: string): string {
  const narrow: string[] = [];
  for (const [, selector, , name] of css.matchAll(RULE)) {
    if (/\.w\d+$/.test(name)) continue;
    narrow.push(`${selector.trim()}{background-image:url(${name}.w1080.webp)}`);
  }
  return narrow.length ? `${css}@media (max-width:480px){${narrow.join("")}}` : css;
}
