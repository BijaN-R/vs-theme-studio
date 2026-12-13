import { preview, entry, inheritedChromeColor } from './preview.js';
import { setupPicker } from './picker.js';

const $ = id => document.getElementById(id);
const backend = () => window.go.main.App;
const defaultColor = { BG: '#1E2430', FG: '#F1F5F9' };
let selected = { category: 'Cpp Text Editor MEF Items', key: 'method name' };
let state;
let tab = 0;
let slotVersion = 0;
let noticeTimer;
let draftFrame;
let queue = Promise.resolve();

function notice(message, error = false) {
  if (!message) return;
  clearTimeout(noticeTimer);
  const el = $('notice');
  el.textContent = message;
  el.classList.toggle('error', error);
  el.setAttribute('role', error ? 'alert' : 'status');
  el.hidden = false;
  noticeTimer = setTimeout(() => { el.hidden = true; }, error ? 8000 : 4500);
}

function run(task) {
  queue = queue.then(task).catch(error => {
    notice(error?.message ?? String(error), true);
    if (state) render();
  });
  return queue;
}

function apply(newState) {
  state = newState;
  render();
  notice(state.Message);
}

function renderPreview() {
  const panel = $('preview');
  const scroller = panel.querySelector('.code-editor');
  const scroll = [scroller?.scrollLeft ?? 0, scroller?.scrollTop ?? 0];
  const focused = document.activeElement;
  const tokenIndex = Array.from(panel.querySelectorAll('.preview-token')).indexOf(focused);
  panel.replaceChildren(...preview(state.Theme, {
    selected, debug: $('debug').checked, tab, choose,
    setTab: next => { tab = next; renderPreview(); panel.querySelectorAll('.panel-tabs button')[next].focus({ preventScroll: true }); },
  }));
  panel.querySelector('.code-editor').scrollTo(...scroll);
  if (tokenIndex >= 0) panel.querySelectorAll('.preview-token')[tokenIndex]?.focus({ preventScroll: true });
}

function inheritedColor(slot) {
  return slot === 'BG' ? inheritedChromeColor(state.Theme, selected.category, selected.key) : '';
}

function renderColors(value = entry(state.Theme, selected.category, selected.key)) {
  for (const slot of ['BG', 'FG']) {
    const id = slot.toLowerCase();
    const color = value?.[slot] ?? '';
    $(id + '-enabled').checked = Boolean(color);
    const inherited = inheritedColor(slot);
    $(id + '-hex').value = color;
    $(id + '-hex').placeholder = inherited || '#RRGGBB';
    $(id + '-swatch').style.setProperty('--swatch', color || inherited || 'transparent');
  }
}

function render() {
  $('source').textContent = state.Source;
  $('overwrite-label').textContent = state.CanOverwrite ? 'Save (Overwrite .vsix)' : 'Save .vsix';
  const variant = $('variant');
  variant.replaceChildren(...state.Variants.map((name, index) => new Option(name, String(index))));
  variant.value = String(state.Variant);
  variant.hidden = $('variant-label').hidden = state.Variants.length < 2;
  $('theme-name').value = state.Theme.Name;
  const count = Object.values(state.Theme.Categories).reduce((sum, category) => sum + (category.Entries?.length ?? 0), 0);
  $('count').textContent = count + ' tokens';
  $('category').textContent = selected.category;
  $('key').textContent = selected.key;
  renderColors();
  renderPreview();
}

async function choose(category, key) {
  selected = { category, key };
  render();
  const version = ++slotVersion;
  try {
    const slot = await backend().TokenSlot(category, key);
    if (version === slotVersion) {
      $('slot-hint').dataset.slot = slot;
      $('slot-hint').textContent = {
        bg: 'Visual Studio reads the BG slot.',
        fg: 'Visual Studio reads the FG slot.',
        both: 'BG sets the surface. FG sets text or icons.',
      }[slot];
    }
  } catch (error) {
    notice(error?.message ?? String(error), true);
  }
}

function changeColor(target, slot, value) {
  return run(async () => apply(await backend().SetColor(target.category, target.key, slot, value)));
}

function renderMatches() {
  const q = $('search').value.trim().toLowerCase();
  const fragment = document.createDocumentFragment();
  for (const category of Object.keys(state.Theme.Categories).sort()) {
    for (const value of state.Theme.Categories[category].Entries ?? []) {
      if (category === 'Environment' && value.Name.toLowerCase() === 'mainwindowactivecaption') continue;
      if (!(category +' ' + value.Name).toLowerCase().includes(q)) continue;
      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'token-result';
      const text = document.createElement('span');
      text.textContent = value.Name;
      const label = document.createElement('small');
      label.textContent = category;
      text.append(label);
      button.append(text);
      for (const color of [value.BG, value.FG]) {
        const sample = document.createElement('i');
        sample.style.setProperty('--swatch', color || 'transparent');
        button.append(sample);
      }
      button.addEventListener('click', () => {
        $('tokens').close();
        choose(category, value.Name);
      });
      fragment.append(button);
    }
  }
  $('matches').replaceChildren(fragment.childNodes.length ? fragment : 'No matching tokens.');
}

function initialSelection() {
  choose('Cpp Text Editor MEF Items', 'method name');
}

function wire() {
  const picker = setupPicker($, {
    change(target, slot, color) {
      cancelAnimationFrame(draftFrame);
      draftFrame = requestAnimationFrame(() => {
        const theme = state.Theme;
        const oldCategory = theme.Categories[target.category];
        const entries = [...(oldCategory?.Entries ?? [])];
        const index = entries.findIndex(item => item.Name.toLowerCase() === target.key.toLowerCase());
        const value = { ...(entries[index] ?? { Name: target.key }), [slot]: color };
        if (index >= 0) entries[index] = value;
        else entries.push(value);
        theme.Categories[target.category] = { ...oldCategory, Entries: entries };
        renderPreview();
        renderColors(value);
        if (oldCategory) theme.Categories[target.category] = oldCategory;
        else delete theme.Categories[target.category];
      });
    },
    commit(target, slot, color) {
      cancelAnimationFrame(draftFrame);
      changeColor(target, slot, color);
    },
  });
  $('open').onclick = () => run(async () => {
    const next = await backend().Open();
    if (next.Message) {
      state = next;
      initialSelection();
      notice(next.Message);
    }
  });
  const save = kind => run(async () => notice(await backend().Save(kind, '', '', true)));
  $('save-pkg').onclick = () => save('pkgdef');
  $('overwrite').onclick = () => save('overwrite');
  $('new').onclick = () => run(() => {
    $('export-name').value = state.Theme.Name;
    $('fallback').value = 'dark';
    $('export').showModal();
  });
  $('export-form').onsubmit = event => {
    event.preventDefault();
    const args = [$('export-name').value, $('publisher').value, $('fallback').value === 'dark'];
    $('export').close();
    run(async () => notice(await backend().Save('new', ...args)));
  };
  document.querySelectorAll('[data-close]').forEach(button => {
    button.onclick = () => button.closest('dialog').close();
  });
  $('about').onclick = () => $('about-dialog').showModal();
  $('variant').onchange = event => {
    const variant = Number(event.target.value);
    run(async () => apply(await backend().SelectVariant(variant)));
  };
  $('theme-name').onchange = event => {
    const name = event.target.value;
    run(async () => apply(await backend().Rename(name)));
  };
  $('reset').onclick = () => {
    const { category, key } = selected;
    run(async () => apply(await backend().ResetToken(category, key)));
  };
  $('sync').onclick = () => run(async () => apply(await backend().SyncExplorer()));
  $('repair').onclick = () => run(async () => apply(await backend().FixDarkUI()));
  $('debug').onchange = renderPreview;
  $('browse').onclick = () => {
    $('search').value = '';
    renderMatches();
    $('tokens').showModal();
    $('search').focus();
  };
  $('search').oninput = renderMatches;
  for (const slot of ['BG', 'FG']) {
    const id = slot.toLowerCase();
    const input = $(id + '-hex');
    input.onchange = () => changeColor(selected, slot, input.value);
    input.onkeydown = event => { if (event.key === 'Enter') input.blur(); };
    $(id + '-enabled').onchange = event =>
      changeColor(selected, slot, event.target.checked ? inheritedColor(slot) || defaultColor[slot] : '');
    $(id + '-swatch').onclick = () => {
      picker.open(selected, slot, entry(state.Theme, selected.category, selected.key)?.[slot] || inheritedColor(slot) || defaultColor[slot], $(id + '-swatch'));
    };
  }
  $('theme-name').onkeydown = event => { if (event.key === 'Enter') $('theme-name').blur(); };
  document.addEventListener('keydown', event => {
    if (event.ctrlKey && event.key.toLowerCase() === 'o' && !document.querySelector('dialog[open]')) {
      event.preventDefault();
      $('open').click();
    }
  });
}

async function start() {
  state = await backend().State();
  wire();
  initialSelection();
}

start().catch(error => notice(error?.message ?? String(error), true));
