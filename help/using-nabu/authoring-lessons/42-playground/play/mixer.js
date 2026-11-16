// Colour mixer: three sliders set the swatch and show the CSS for it.
const ids = ['r', 'g', 'b'];
function mix() {
  const [r, g, b] = ids.map((id) => document.getElementById(id).value);
  ids.forEach((id, i) => (document.getElementById(id + 'v').textContent = [r, g, b][i]));
  const css = `rgb(${r} ${g} ${b})`;
  document.getElementById('swatch').style.background = css;
  document.getElementById('css').textContent = css;
}
ids.forEach((id) => document.getElementById(id).addEventListener('input', mix));
mix();
