import { codeLines } from './code.js';

const env = 'Environment';
const editor = 'Text Editor Text Manager Items';
const cpp = 'Cpp Text Editor MEF Items';
const roslyn = 'Roslyn Text Editor MEF Items';
const language = 'Text Editor Language Service Items';
const controls = 'CommonControls';
const documentColors = 'CommonDocument';
const dialog = 'ThemedDialog';
const shell = 'Shell';
const shellInternal = 'ShellInternal';
const fluentBackgrounds = {
  [env]: {
    CommandBarGradientBegin: [shellInternal, 'EnvironmentLayeredBackground'],
    FileTabBackground: [shellInternal, 'EnvironmentTabInactive'],
    FileTabSelectedBackground: [shellInternal, 'EnvironmentTab'],
    ToolWindowBackground: [shellInternal, 'EnvironmentHeader'],
    StatusBarDefault: [shellInternal, 'StatusBarBackgroundFillRest'],
    StatusBarDebugging: [shellInternal, 'StatusBarBackgroundFillDebugging'],
  },
  TreeView: {
    Background: [shell, 'SolidBackgroundFillTertiary'],
    SelectedItemActive: [shell, 'ControlFillDefault'],
    SelectedItemInactive: [shell, 'SubtleFillSecondary'],
  },
};
const syntax = ['Comment', 'Identifier', 'Keyword', 'Number', 'String'];

export function entry(theme, category, key) {
  return theme.Categories[category]?.Entries?.find(token => token.Name.toLowerCase() === key.toLowerCase());
}

const captionDefault = '#171B24';

function lightenChrome(color, percent) {
  const rgb = color.slice(1, 7).match(/../g).map(channel => {
    const value = Number.parseInt(channel, 16);
    return (value + Math.round((255 - value) * percent / 100)).toString(16).padStart(2, '0');
  });
  return '#' + rgb.join('').toUpperCase() + color.slice(7);
}

export function inheritedChromeColor(theme, category, key) {
  if (category !== shellInternal) return '';
  const classic = entry(theme, env, 'MainWindowActiveCaption')?.BG ||
    entry(theme, env, 'CommandBarGradientBegin')?.BG || captionDefault;
  const caption = entry(theme, shellInternal, 'EnvironmentBackground')?.BG || classic;
  switch (key) {
    case 'EnvironmentBackground': return classic;
    case 'EnvironmentBody': return caption;
    case 'EnvironmentBorderInactive': return lightenChrome(caption, 10);
    case 'EnvironmentLayeredBorder': {
      const toolbar = entry(theme, shellInternal, 'EnvironmentLayeredBackground')?.BG ||
        entry(theme, env, 'CommandBarGradientBegin')?.BG || caption;
      return lightenChrome(toolbar, 5);
    }
    default: return '';
  }
}

export function preview(theme, { selected, debug, tab, choose, setTab }) {
  const match = (category, key) => {
    const direct = entry(theme, category, key);
    if (direct) return direct;
    if (category === language) return entry(theme, cpp, key) ?? entry(theme, roslyn, key);
    if (category === cpp) return entry(theme, roslyn, key) ?? entry(theme, language, key);
  };

  function element(tag, className, ...children) {
    const node = document.createElement(tag);
    node.className = className;
    node.append(...children);
    return node;
  }

  function decoration(className, label = '') {
    const icon = element('span', className, label);
    icon.setAttribute('aria-hidden', 'true');
    return icon;
  }

  function fileLabel(name, type) {
    return [decoration('file-icon ' + type, type === 'csharp' ? 'C#' : '{}'), element('span', 'file-name', name)];
  }

  function token(category, key, bg, fg, content, className = '', tag = 'span') {
    const node = element(tag, 'preview-token ' + className);
    const color = match(category, key);
    node.append(...(Array.isArray(content) ? content : [content]));
    const fluent = bg && fluentBackgrounds[category]?.[key];
    const modernBG = fluent && match(...fluent)?.BG;
    if (bg) node.style.backgroundColor = modernBG || color?.BG || bg;
    if (fg) node.style.color = fg.startsWith('bg:') ? color?.BG || fg.slice(3) : color?.FG || fg;
    if (modernBG) [category, key] = fluent;
    node.title = category + ' / ' + key;
    node.dataset.category = category;
    node.dataset.key = key;
    node.classList.toggle('selected-token', category === selected.category && key.toLowerCase() === selected.key.toLowerCase());
    node.tabIndex = 0;
    node.setAttribute('role', 'button');
    node.addEventListener('keydown', event => {
      if (event.target !== node || !['Enter', ' '].includes(event.key)) return;
      event.preventDefault();
      choose(category, key);
    });
    node.addEventListener('click', event => {
      event.stopPropagation();
      choose(category, key);
    });
    return node;
  }

  const text = (category, key, fallback, content, className = '') => token(category, key, '', 'bg:' + fallback, content, className);

  const menu = token(env, 'CommandBarGradientBegin', 'transparent', '', [
    ...['File', 'Edit', 'View', 'Git', 'Project', 'Build', 'Debug', 'Tools'].map(label =>
      label === 'View'
        ? token(env, 'CommandBarMenuItemMouseOver', '#2A3447', '#FFFFFF', label, 'menu-item')
        : text(env, 'CommandBarTextActive', '#CBD5E1', label, 'menu-item')),
  ], 'menu');
  const windowControls = element('span', 'preview-window-controls',
    ...['minimize', 'restore', 'close'].map(name => decoration('preview-window-control ' + name)));
  windowControls.setAttribute('aria-hidden', 'true');
  windowControls.addEventListener('click', event => event.stopPropagation());

  const chromeColor = key => inheritedChromeColor(theme, shellInternal, key);
  const titleBackground = chromeColor('EnvironmentBackground');
  const titleText = match(env, 'MainWindowActiveCaption')?.FG || '#D0D7E2';
  const top = token(shellInternal, 'EnvironmentBackground', titleBackground, titleText, [
    text(env, 'IconGeneralFill', '#999999', '◆', 'ide-mark'), menu,
    token('SearchControl', 'Unfocused', '#1F2533', '#94A3B8', [decoration('search-mark'), 'Search (Ctrl+Q)'], 'ide-search'),
    windowControls,
  ], 'ide-title', 'div');
  const toolbarBackground = match(shellInternal, 'EnvironmentLayeredBackground')?.BG ||
    match(env, 'CommandBarGradientBegin')?.BG || titleBackground;
  function toolbarGroup(children) {
    const group = token(shellInternal, 'EnvironmentLayeredBorder', '', '', children, 'toolbar-preview-group');
    group.style.backgroundColor = toolbarBackground;
    group.style.borderColor = match(shellInternal, 'EnvironmentLayeredBorder')?.BG || chromeColor('EnvironmentLayeredBorder');
    group.setAttribute('aria-label', 'Toolbar group border');
    return group;
  }
  const toolbar = token(shellInternal, 'EnvironmentBackground', titleBackground, '', [
    toolbarGroup([
      decoration('toolbar-preview-glyph', '←'), decoration('toolbar-preview-glyph', '→'),
      decoration('ui-icon icon-open'), decoration('ui-icon icon-download'),
      element('span', 'toolbar-preview-label', 'Release ▾'),
      element('span', 'toolbar-preview-label', 'Any CPU ▾'),
      element('span', 'toolbar-preview-label', '▷ Start'),
    ]),
    toolbarGroup([
      decoration('toolbar-preview-glyph', '↶'), decoration('toolbar-preview-glyph', '↷'),
      decoration('toolbar-preview-glyph', '☰'),
    ]),
  ], 'ide-toolbar', 'div');
  const bodyGap = token(shellInternal, 'EnvironmentBody', chromeColor('EnvironmentBody'), '', '', 'ide-body-gap');
  bodyGap.setAttribute('aria-label', 'Gap between toolbar and tabs');

  const tabs = token(env, 'FileTabBackground', '#151922', '', [
    token(env, 'FileTabSelectedBackground', '#1E2430', '', [
      text(env, 'FileTabSelectedText', '#F1F5F9', fileLabel('ThemeEngine.cs', 'csharp'), 'tab-label'),
      decoration('tab-close', '×'),
    ], 'file-tab active-file'),
    text(env, 'FileTabText', '#8B98AD', fileLabel('Program.cs', 'csharp'), 'file-tab'),
    token(env, 'FileTabHotGradientTop', '#252C3B', '',
      text(env, 'FileTabHotText', '#E2E8F0', fileLabel('manifest.json', 'json'), 'tab-label'), 'file-tab'),
  ], 'file-tabs', 'div');

  const plain = match(editor, 'Plain Text');
  const editorPane = token(editor, 'Plain Text', '#0F131C', '#D8DEE9', codeLines.map(line => {
    const number = token(cpp, 'Line Number', '', '#5B677D', String(line.num), 'line-number');
    const margin = token(editor, 'Indicator Margin', plain?.BG || '#0F131C', '', [
      element('b', 'breakpoint', line.bp ? '●' : ''), number,
    ], 'gutter');
    const parts = line.tokens.map(([value, key, marked]) => {
      if (!key) return value;
      const category = syntax.includes(key) ? language : cpp;
      const rendered = token(category, key, key === 'brace matching' ? '#3B4B6B' : '', plain?.FG || '#D8DEE9', value);
      if (marked) rendered.style.backgroundColor = match(editor, 'Selected Text')?.BG || '#2E436E';
      return rendered;
    });
    const row = line.active
      ? token(cpp, 'CurrentLineActiveFormat', '#1B2230', '', parts, 'code-content')
      : element('span', 'code-content', ...parts);
    return element('div', 'code-line', margin, row);
  }), 'code-editor', 'div');

  const output = () => token('Output Window', 'Plain Text', '#131720', '#B8C4D4', [
    element('div', '', '1>------ Build started: ThemeEngine, Release Any CPU ------'),
    element('div', '', '1>ThemeEngine → bin/Release/net9.0/ThemeEngine.dll'),
    token('Output Window', 'Selected Text', '#2E436E', '#FFFFFF', 'Build: 1 succeeded, 0 failed, 0 skipped'),
  ], 'sample output', 'div');

  const options = () => token(dialog, 'WindowPanel', '#1C212C', '#E2E8F0', [
    token(env, 'Window', '#161B24', '', [
      text(dialog, 'HeaderText', '#F1F5F9', 'Tools › Options'),
      text(env, 'WindowText', '#E2E8F0', 'Environment › General'),
      text(env, 'WindowText', '#E2E8F0', 'Text Editor › C#'),
    ], 'option-nav'),
    element('div', 'option-fields',
      element('div', 'sample-field', 'Theme', token(controls, 'TextBoxBackground', '#131720', '', text(controls, 'TextBoxText', '#F1F5F9', theme.Name), 'mock-input')),
      element('div', 'sample-field', 'Preset', token(controls, 'ComboBoxBackground', '#131720', '', text(controls, 'ComboBoxText', '#E2E8F0', 'Dark (Default)  ▾'), 'mock-input')),
      element('div', 'sample-field', token(controls, 'CheckBoxBackground', '#131720', '', text(controls, 'CheckBoxGlyph', '#60A5FA', '✓'), 'mock-check'), text(controls, 'CheckBoxText', '#E2E8F0', 'Rich client visual experience')),
      element('div', 'sample-field',
        token(controls, 'Button', '#2A3242', '#E2E8F0', 'OK', 'mock-button'),
        token(controls, 'ButtonHover', '#374359', '#FFFFFF', 'Apply', 'mock-button'),
        text(dialog, 'Hyperlink', '#60A5FA', 'Help'))),
  ], 'sample options', 'div');

  function extensions() {
    const item = (name, description, active) => {
      const title = text(documentColors, active ? 'ListItemTextSelected' : 'ListItemText', active ? '#FFFFFF' : '#E2E8F0', [
        element('strong', '', name), element('small', '', description),
      ]);
      const detail = text(documentColors, 'Hyperlink', '#60A5FA', active ? 'Uninstall' : 'More Info');
      return active
        ? token(documentColors, 'ListItemBackgroundSelected', '#2A3F66', '', [title, detail], 'extension-row', 'div')
        : element('div', 'extension-row', title, detail);
    };
    return token(documentColors, 'Page', '#161B24', '#E2E8F0', [
      text(documentColors, 'HeaderText', '#F8FAFC', 'Manage Extensions'),
      element('div', 'extension-tabs',
        text(controls, 'InnerTabActiveText', '#F8FAFC', 'Installed (12)', 'current'),
        text(controls, 'InnerTabInactiveText', '#94A3B8', 'Browse'),
        text(controls, 'InnerTabInactiveText', '#94A3B8', 'Updates (2)')),
      item('Passenger IDE Dark Theme', 'Custom Visual Studio color theme', true),
      item('GitHub Copilot Completions', 'AI pair programmer for Visual Studio', false),
    ], 'sample extensions', 'div');
  }

  const paneButtons = ['Output', 'Options', 'Extension Manager'].map((name, index) => {
    const node = element('button', index === tab ? 'current' : '', name);
    node.setAttribute('aria-pressed', String(index === tab));
    node.addEventListener('click', event => {
      event.stopPropagation();
      setTab(index);
    });
    return node;
  });
  const paneTabs = token(shellInternal, 'EnvironmentBody', chromeColor('EnvironmentBody'), '', paneButtons, 'panel-tabs', 'div');
  const sample = element('div', 'lower-pane', paneTabs, [output, options, extensions][tab]());
  const tree = token(env, 'ToolWindowBackground', '#0F131C', '', [
    text(env, 'ToolWindowText', '#CBD5E1', ['Solution Explorer', decoration('tree-close', '×')], 'tree-heading'),
    token('TreeView', 'Background', '#0F131C', '#CBD5E1', [
      element('div', 'tree-row', decoration('tree-disclosure', '▾'), decoration('solution-mark', '◈'), "Solution 'ThemeEngine'"),
      element('div', 'tree-row indent', decoration('tree-disclosure', '▾'), ...fileLabel('ThemeEngine', 'csharp')),
      token('TreeView', 'SelectedItemActive', '#2A3F66', '#FFFFFF', fileLabel('ThemeEngine.cs', 'csharp'), 'tree-row file', 'div'),
      token('TreeView', 'SelectedItemInactive', '#232B3A', '#CBD5E1', fileLabel('Program.cs', 'csharp'), 'tree-row file', 'div'),
      element('div', 'tree-row file', ...fileLabel('manifest.json', 'json')),
      element('div', 'tree-row file', decoration('tree-disclosure', '▸'), 'Properties'),
    ], 'tree', 'div'),
  ], 'tool-window', 'div');
  const explorerFrame = token(shellInternal, 'EnvironmentBorderInactive', chromeColor('EnvironmentBorderInactive'), '', tree, 'solution-frame', 'div');
  explorerFrame.setAttribute('aria-label', 'Solution Explorer border');

  const statusKey = debug ? 'StatusBarDebugging' : 'StatusBarDefault';
  const fallbackStatus = match(env, 'StatusBarText')?.BG || '#F1F5F9';
  const statusTextKey = debug ? 'StatusBarTextFillDebugging' : 'StatusBarTextFillRest';
  const statusText = match(shellInternal, statusTextKey)?.BG;
  const status = token(env, statusKey, debug ? '#B45309' : '#1F3A5F', fallbackStatus, [
    statusText
      ? text(shellInternal, statusTextKey, fallbackStatus, debug ? 'Debugging' : 'Ready')
      : element('span', '', debug ? 'Debugging' : 'Ready'),
    element('span', 'status-items',
      element('span', '', '↑0/↓0'),
      element('span', 'status-item', decoration('ui-icon icon-git-changes'), element('span', 'visually-hidden', 'Git changes: '), '2'),
      element('span', 'status-item', decoration('ui-icon icon-git-branch'), element('span', 'visually-hidden', 'Git branch: '), 'main'),
      element('span', '', 'ThemeEngine')),
  ], 'ide-status', 'div');
  if (statusText) status.style.color = statusText;

  return [
    top, toolbar, bodyGap, element('div', 'ide-layout', element('div', 'ide-left', tabs, editorPane, sample), explorerFrame),
    status,
  ];
}
