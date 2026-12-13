const clamp = (number, min, max) => Math.min(max, Math.max(min, number));

function fromHex(input) {
  let hex = input.trim().replace(/^#/, '');
  if (hex.length === 3) hex = [...hex].map(char => char + char).join('');
  if (!/^(?:[\da-f]{6}|[\da-f]{8})$/i.test(hex)) return;
  const [r, g, b, a = 255] = hex.match(/../g).map(pair => parseInt(pair, 16));
  return fromRGB(r, g, b, a);
}

function fromRGB(r, g, b, a) {
  const max = Math.max(r, g, b);
  const delta = max - Math.min(r, g, b);
  let hue = 0;
  if (delta) {
    if (max === r) hue = (g - b) / delta;
    else if (max === g) hue = 2 + (b - r) / delta;
    else hue = 4 + (r - g) / delta;
  }
  return { h: (hue * 60 + 360) % 360, s: max ? delta / max : 0, v: max / 255, a };
}

function toRGB({ h, s, v }) {
  const channel = offset => {
    const k = (offset + h / 60) % 6;
    return Math.round(255 * v * (1 - s * Math.max(0, Math.min(k, 4 - k, 1))));
  };
  return [channel(5), channel(3), channel(1)];
}

function toHex(color) {
  const channels = toRGB(color);
  if (color.a < 255) channels.push(color.a);
  return '#' + channels.map(n => n.toString(16).padStart(2, '0')).join('').toUpperCase();
}

export function setupPicker($, { change, commit }) {
  const dialog = $('picker');
  const plane = $('sv');
  let color, target, slot;
  let changed = false;
  let pointer, anchor;
  const fields = (container, labels, maxima, handler) => labels.map((name, index) => {
    const label = document.createElement('label');
    label.textContent = name;
    const input = document.createElement('input');
    input.type = 'number';
    input.min = 0;
    input.max = maxima[index];
    input.onchange = () => handler();
    input.onkeydown = event => { if (event.key === 'Enter') input.blur(); };
    label.append(input);
    $(container).append(label);
    return input;
  });
  const values = inputs => inputs.map(input => clamp(Number(input.value), 0, Number(input.max)));
  const rgb = fields('rgb', ['R', 'G', 'B'], [255, 255, 255], () => {
    color = fromRGB(...values(rgb), color.a);
    update();
    finish();
  });
  const hsv = fields('hsv', ['H (°)', 'S (%)', 'V (%)'], [359, 100, 100], () => {
    const [h, s, v] = values(hsv);
    color = { h, s: s / 100, v: v / 100, a: color.a };
    update();
    finish();
  });

  function position() {
    const gap = 10;
    const bounds = anchor.getBoundingClientRect();
    const { offsetWidth: width, offsetHeight: height } = dialog;
    const left = bounds.left - width - gap;
    dialog.style.left = Math.max(gap, left) + 'px';
    dialog.style.top = Math.max(gap, Math.min(bounds.top - 26, window.innerHeight - height - gap)) + 'px';
  }

  window.addEventListener('resize', () => { if (dialog.open) position(); });

  function render() {
    plane.style.setProperty('--hue', color.h);
    plane.style.setProperty('--s', color.s * 100 + '%');
    plane.style.setProperty('--v', (1 - color.v) * 100 + '%');
    $('hue').value = Math.floor(color.h);
    $('alpha').value = color.a;
    $('hue-value').value = Math.floor(color.h) + '°';
    $('alpha-value').value = color.a;
    $('picker-hex').value = toHex(color);
    toRGB(color).forEach((value, i) => { rgb[i].value = value; });
    [Math.floor(color.h), Math.round(color.s * 100), Math.round(color.v * 100)].forEach((value, i) => { hsv[i].value = value; });
  }

  function update() {
    changed = true;
    render();
    change(target, slot, toHex(color));
  }

  function finish() {
    if (!changed) return;
    changed = false;
    commit(target, slot, toHex(color));
  }

  function move(event) {
    const rect = plane.getBoundingClientRect();
    color.s = clamp((event.clientX - rect.left) / rect.width, 0, 1);
    color.v = 1 - clamp((event.clientY - rect.top) / rect.height, 0, 1);
    update();
  }

  plane.onpointerdown = event => {
    pointer = event.pointerId;
    plane.setPointerCapture(pointer);
    move(event);
  };
  plane.onpointermove = event => { if (event.pointerId === pointer) move(event); };
  plane.onlostpointercapture = () => { pointer = undefined; finish(); };
  for (const [id, channel] of [['hue', 'h'], ['alpha', 'a']]) {
    $(id).oninput = event => {
      color[channel] = Number(event.target.value);
      update();
    };
    $(id).onchange = finish;
  }
  $('picker-hex').oninput = event => event.target.setCustomValidity('');
  $('picker-hex').onchange = event => {
    const parsed = fromHex(event.target.value);
    if (!parsed) {
      event.target.setCustomValidity('Enter a 3-, 6- or 8-digit hex color.');
      event.target.reportValidity();
      return;
    }
    color = parsed;
    update();
    finish();
  };
  $('picker-hex').onkeydown = event => { if (event.key === 'Enter') $('picker-hex').blur(); };
  function clickedOutside(event) {
    if (event.target !== dialog) return false;
    const { left, right, top, bottom } = dialog.getBoundingClientRect();
    return event.clientX < left || event.clientX >= right || event.clientY < top || event.clientY >= bottom;
  }

  let backdropPointerDown = false;
  dialog.addEventListener('pointerdown', event => { backdropPointerDown = clickedOutside(event); });
  dialog.addEventListener('click', event => {
    if (backdropPointerDown && clickedOutside(event)) dialog.close();
    backdropPointerDown = false;
  });
  dialog.addEventListener('close', finish);

  return {
    open(selection, channel, value, swatch) {
      anchor = swatch;
      target = selection;
      slot = channel;
      color = fromHex(value);
      changed = false;
      backdropPointerDown = false;
      $('picker-title').textContent = channel === 'BG' ? 'Background Color (HSV)' : 'Foreground Color (HSV)';
      $('picker-hex').setCustomValidity('');
      render();
      dialog.showModal();
      position();
    },
  };
}
