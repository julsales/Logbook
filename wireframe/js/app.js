var hasOpenedNote = false;
var recentNotes = [];
var currentFilter = 'all';
var quizResults = {};

function $(id) { return document.getElementById(id); }
function $$(selector) { return Array.from(document.querySelectorAll(selector)); }

function escapeHtml(text) {
  var div = document.createElement('div');
  div.textContent = text || '';
  return div.innerHTML;
}

function show(id, value) {
  var el = $(id);
  if (el) el.style.display = value || 'block';
}

function hide(id) {
  var el = $(id);
  if (el) el.style.display = 'none';
}

function setText(id, value) {
  var el = $(id);
  if (el) el.textContent = value;
}

function setActive(selector, match) {
  $$(selector).forEach(function(el) { el.classList.toggle('active', match(el)); });
}

function setSidebarActive(title) {
  setActive('.nav-item', function(el) { return el.title === title; });
}

function setBackButton(visible) {
  var btn = $('backBtn');
  if (btn) btn.classList.toggle('visible', visible);
}

function hideAllViews() {
  [
    'emptyState',
    'studyContent',
    'settingsContent',
    'generalChatContent',
    'noteContent',
    'flashcardsContent',
    'quizContent'
  ].forEach(hide);
}

function closeAIDrawer() {
  var drawer = $('aiDrawer');
  if (drawer) drawer.classList.remove('open');
}

function closeAllDropdowns() {
  $$('.dropdown-menu').forEach(function(menu) { menu.classList.remove('visible'); });
}

function openNoteList() {
  var panel = $('panelGroup');
  var backdrop = $('noteListBackdrop');
  if (panel) panel.classList.add('open');
  if (backdrop) backdrop.classList.add('visible');
}

function closeNoteList() {
  var panel = $('panelGroup');
  var backdrop = $('noteListBackdrop');
  if (panel) panel.classList.remove('open');
  if (backdrop) backdrop.classList.remove('visible');
}

function toggleNoteList() {
  isNoteListOpen() ? closeNoteList() : openNoteList();
}

function isNoteListOpen() {
  var panel = $('panelGroup');
  return !!panel && panel.classList.contains('open');
}

function resetMainView() {
  hideAllViews();
  hide('viewTabs');
  hide('askAiBtn');
  show('emptyState', 'flex');
  setText('mainMeta', 'Select a note to read');
  setBackButton(false);
  setActive('.note-card', function() { return false; });
  setActive('.view-tab', function(tab) { return tab.dataset.view === 'note'; });
}

function showStaticPage(id, title, navTitle, display) {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  setSidebarActive(navTitle);
  hideAllViews();
  hide('viewTabs');
  hide('askAiBtn');
  show(id, display || 'block');
  setText('mainMeta', title);
  setBackButton(true);
}

function toggleTheme() {
  var root = document.documentElement;
  var next = root.getAttribute('data-theme') === 'light' ? 'dark' : 'light';
  root.setAttribute('data-theme', next);
}

function showPanels() {
  closeAIDrawer();
  closeAllDropdowns();
  setSidebarActive('Notes');
  setBackButton(false);
  setText('mainMeta', 'Select a note to read');

  if (!hasOpenedNote) {
    resetMainView();
  } else {
    hideAllViews();
    show('studyContent', 'flex');
    switchView('note');
  }

  openNoteList();
}

function switchView(view) {
  closeAllDropdowns();
  setActive('.view-tab', function(tab) { return tab.dataset.view === view; });
  hide('emptyState');
  show('noteContent', view === 'note' ? 'block' : 'none');
  show('flashcardsContent', view === 'flashcards' ? 'block' : 'none');
  show('quizContent', view === 'quiz' ? 'block' : 'none');
}

function openSettings() {
  showStaticPage('settingsContent', 'Settings', 'Settings');
}

function openSettingsSection(section, title) {
  openSettings();
  switchSettingsSection(section);
  setText('mainMeta', title || 'Settings');
}

function openModelSettings() {
  openSettingsSection('ai', 'Model selection');
}

function openSyncSettings() {
  openSettingsSection('integrations', 'Sync');
}

function openObsidianSync() {
  openSettingsSection('integrations', 'Obsidian sync');
}

function openNotionSync() {
  openSettingsSection('integrations', 'Notion sync');
}

function switchSettingsSection(section) {
  setActive('.settings-nav-item', function(item) { return item.dataset.settingsSection === section; });
  $$('.settings-panel').forEach(function(panel) {
    panel.classList.toggle('active', panel.id === 'settings-' + section);
  });
}

function switchToGeneralChat() {
  showStaticPage('generalChatContent', 'General Chat', 'General Chat', 'flex');
  var input = $('generalChatInput');
  if (input) setTimeout(function() { input.focus(); }, 50);
}

function closeNotes() {
  hasOpenedNote = false;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  resetMainView();
}

function selectNote(title, cardEl) {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  setSidebarActive('Notes');

  setActive('.note-card', function(card) { return card === cardEl; });
  show('viewTabs', 'inline-flex');
  show('askAiBtn', 'inline-flex');
  setBackButton(false);
  setText('mainMeta', 'Last edited Jun 13');
  setText('noteTitle', title);
  setText('notePath', 'Biology / Cell Biology - imported from Obsidian');

  hideAllViews();
  show('studyContent', 'flex');
  switchView('note');
  rememberNote(title, cardEl);
}

function rememberNote(title, cardEl) {
  var preview = cardEl && cardEl.querySelector('.note-card-preview');
  var meta = cardEl && cardEl.querySelector('.note-card-meta');

  recentNotes = recentNotes.filter(function(note) { return note.title !== title; });
  recentNotes.unshift({
    title: title,
    preview: preview ? preview.textContent : '',
    meta: meta ? meta.textContent : 'Just now',
    openedAt: Date.now()
  });

  recentNotes = recentNotes.slice(0, 20);
  if (currentFilter === 'recent') renderRecentList();
}

function openRecentNote(item, cardEl) {
  selectNote(item.title, cardEl);
}

function newNote() {
  var title = prompt('New note title:', 'Untitled');
  if (!title) return;

  var card = document.createElement('div');
  card.className = 'note-card';
  card.innerHTML = [
    '<div class="note-card-title">' + escapeHtml(title) + '</div>',
    '<div class="note-card-preview">Start writing&hellip;</div>',
    '<div class="note-card-meta"><span>Just now</span><span>&#183;</span><span>0 cards</span></div>'
  ].join('');
  card.onclick = function() { selectNote(title, card); };

  var list = $('treeDefault');
  if (list) list.insertBefore(card, list.firstChild);
  selectNote(title, card);
}

function addTag() {
  var tag = prompt('Tag name:');
  var editor = $('tagEditor');
  if (!tag || !editor) return;

  var chip = document.createElement('span');
  chip.className = 'tag-chip';
  chip.innerHTML = escapeHtml(tag) + ' <span class="tag-remove" onclick="this.parentElement.remove()">&#x2715;</span>';
  editor.insertBefore(chip, editor.querySelector('.tag-add-btn'));
}

function toggleBranch(el) {
  var branch = el.closest('.tree-branch');
  if (!branch) return;

  var expanded = branch.classList.toggle('expanded');
  var chevron = el.querySelector('.tree-chevron');
  if (chevron) chevron.classList.toggle('open', expanded);
}

function selectChildSubject() {
  resetMainView();
  openNoteList();
}

function setFilter(filter) {
  currentFilter = filter;
  setActive('.note-list-filters .chip', function(chip) { return chip.id === 'chip' + capitalize(filter); });

  show('treeDefault', filter === 'recent' ? 'none' : 'block');
  show('treeRecent', filter === 'recent' ? 'block' : 'none');
  if (filter === 'recent') renderRecentList();
}

function capitalize(value) {
  return value.charAt(0).toUpperCase() + value.slice(1);
}

function renderRecentList() {
  var list = $('treeRecent');
  if (!list) return;

  if (!recentNotes.length) {
    list.innerHTML = '<div class="hint-empty">No notes opened yet.</div>';
    return;
  }

  list.innerHTML = recentNotes.map(function(note) {
    return [
      '<div class="note-card" data-title="' + escapeHtml(note.title) + '">',
      '<div class="note-card-title">' + escapeHtml(note.title) + '</div>',
      '<div class="note-card-preview">' + escapeHtml(note.preview) + '</div>',
      '<div class="note-card-meta">' + escapeHtml(note.meta) + '</div>',
      '</div>'
    ].join('');
  }).join('');

  $$('#treeRecent .note-card').forEach(function(card, index) {
    card.onclick = function() { openRecentNote(recentNotes[index], card); };
  });
}

function getContentScale() {
  var value = getComputedStyle(document.documentElement).getPropertyValue('--content-scale');
  return parseFloat(value) || 1;
}

function setContentScale(value) {
  document.documentElement.style.setProperty('--content-scale', value);
  var preview = $('fontPreview');
  if (preview) preview.style.fontSize = (1.125 * value) + 'rem';
}

function startFlashcardReview() {
  alert('Flashcard review would start a focused review flow for this note.');
}

function startQuizSession() {
  alert('Quiz session started. Pick an answer, then confirm each question.');
}

function confirmAnswer(btn) {
  var question = btn.closest('.quiz-question');
  var selected = question && question.querySelector('.quiz-option input:checked');
  if (!selected) return;

  var selectedLabel = selected.closest('.quiz-option');
  var isCorrect = selectedLabel.dataset.correct === 'true';
  question.classList.add('answered');
  quizResults[question.dataset.question] = { correct: isCorrect, focus: question.dataset.focus };

  question.querySelectorAll('.quiz-option').forEach(function(option) {
    option.classList.add('locked');
    option.querySelector('input').disabled = true;
  });

  selectedLabel.classList.add(isCorrect ? 'correct' : 'incorrect');
  if (!isCorrect) {
    var correct = question.querySelector('.quiz-option[data-correct="true"]');
    if (correct) correct.classList.add('reveal');
  }

  btn.classList.remove('visible');
  checkQuizComplete();
}

function checkQuizComplete() {
  if ($$('.quiz-question').length !== $$('.quiz-question.answered').length) return;
  var total = Object.keys(quizResults).length;
  var correct = Object.keys(quizResults).filter(function(key) { return quizResults[key].correct; }).length;
  setText('quizScore', correct + ' / ' + total + ' correct');
  $('quizSummary').classList.add('visible');
}

function redoQuiz() {
  quizResults = {};
  $$('.quiz-question').forEach(function(question) {
    question.classList.remove('answered');
    question.querySelector('.quiz-confirm').classList.remove('visible');
    question.querySelectorAll('.quiz-option').forEach(function(option) {
      option.classList.remove('correct', 'incorrect', 'reveal', 'locked');
      option.querySelector('input').disabled = false;
      option.querySelector('input').checked = false;
    });
  });
  $('quizSummary').classList.remove('visible');
  clearFocusMarks();
}

function clearFlashcardMarks() {
  clearFocusMarks();
}

function clearFocusMarks() {
  $$('#noteContent [data-focus], .flashcard').forEach(function(el) { el.classList.remove('highlight', 'marked'); });
  $$('.flashcard-focus-hint, .flashcard-clear-wrapper').forEach(function(el) { el.classList.remove('visible'); });
}

function focusOnWrongs() {
  var wrongFocus = Object.keys(quizResults).map(function(key) {
    return quizResults[key].correct ? null : quizResults[key].focus;
  }).filter(Boolean);
  if (!wrongFocus.length) return;

  $$('#noteContent [data-focus]').forEach(function(el) {
    el.classList.toggle('highlight', wrongFocus.indexOf(el.dataset.focus) !== -1);
  });
  $$('.flashcard').forEach(function(card) {
    card.classList.toggle('marked', wrongFocus.indexOf(card.dataset.focus) !== -1);
  });
  $$('.flashcard-focus-hint, .flashcard-clear-wrapper').forEach(function(el) { el.classList.add('visible'); });
  switchView('note');
}

function regenerateQuiz() {
  if (!confirm('Regenerate quiz? This replaces all current questions with newly generated ones.')) return;
  redoQuiz();
  alert('Quiz regeneration would call the AI backend to generate new questions from the current note.\nIn Phase 1, this is a placeholder.');
}

function openNoteChat() {
  var drawer = $('aiDrawer');
  if (drawer) drawer.classList.add('open');
  var input = $('aiDrawerInput');
  if (input) setTimeout(function() { input.focus(); }, 150);
}

function appendChat(containerId, text, isUser, citations) {
  var container = $(containerId);
  if (!container) return;

  var empty = container.querySelector('.ai-drawer-empty');
  if (empty) empty.remove();

  var msg = document.createElement('div');
  msg.className = 'chat-message' + (isUser ? ' user' : '');
  msg.innerHTML = '<div class="bubble">' + escapeHtml(text) + '</div>' + (citations || '');
  container.appendChild(msg);
  msg.scrollIntoView({ behavior: 'smooth', block: 'end' });
}

function sendNoteChat() {
  var input = $('aiDrawerInput');
  if (!input || !input.value.trim()) return;

  appendChat('aiDrawerMessages', input.value.trim(), true);
  input.value = '';
  hide('aiDrawerEmpty');

  setTimeout(function() {
    appendChat(
      'aiDrawerMessages',
      'The electron transport chain creates a proton gradient across the inner mitochondrial membrane. Complex IV reduces O2 to H2O.',
      false,
      '<div class="citation-row"><span class="citation-chip note">No. Mitochondria</span></div>'
    );
  }, 600);
}

function sendGeneralChat() {
  var input = $('generalChatInput');
  if (!input || !input.value.trim()) return;

  appendChat('generalChatMessages', input.value.trim(), true);
  input.value = '';

  setTimeout(function() {
    appendChat(
      'generalChatMessages',
      'Found references in 3 notes: Mitochondria, Plasma Membrane, and textbook-chapter-5.md.',
      false,
      '<div class="citation-row"><span class="citation-chip note">No. Mitochondria</span><span class="citation-chip note">No. Plasma Membrane</span><span class="citation-chip kb">No. textbook-ch5</span></div>'
    );
  }, 600);
}

function openImportMenu(type) {
  closeAllDropdowns();
  var label = { obsidian: 'Obsidian vault', pdf: 'PDF file', txt: 'TXT file' }[type] || 'files';
  simulateProgress([
    [0, 'Scanning ' + label + '...'],
    [35, 'Importing ' + label + '...'],
    [70, 'Processing ' + label + '...'],
    [100, 'Done importing ' + label]
  ]);
}

function simulateProgress(steps) {
  steps.forEach(function(step, index) {
    setTimeout(function() { setImportProgress(step[0], step[1]); }, index * 700);
  });
  setTimeout(hideProgress, steps.length * 700 + 500);
}

function setImportProgress(pct, label) {
  var fill = $('progressFill');
  show('progressStrip', 'flex');
  if (fill) fill.style.width = pct + '%';
  setText('progressLabel', label);
}

function hideProgress() {
  var strip = $('progressStrip');
  if (strip) strip.classList.remove('visible');
  hide('progressStrip');
}

function cancelProgress() {
  hideProgress();
}

function exportNote(format) {
  closeAllDropdowns();
  var label = { markdown: 'Markdown (.md)', txt: 'Plain text (.txt)', json: 'JSON (.json)', anki: 'Anki (.apkg)', pdf: 'PDF (.pdf)' }[format] || format;
  alert('Share as ' + label + '\n\nThe final app writes or sends the current note through the selected destination.');
}

function copyAsMarkdown() {
  closeAllDropdowns();
  alert('Current note copied as Markdown.\n\nThe final app writes sanitized Markdown to the clipboard.');
}

function showOnboarding() { var el = $('onboardingOverlay'); if (el) el.classList.add('visible'); }
function hideOnboarding() { var el = $('onboardingOverlay'); if (el) el.classList.remove('visible'); }
function createWorkspace() { alert('Workspace creation would open here.'); hideOnboarding(); }
function openExistingWorkspace() { alert('Open workspace folder picker would open here.'); }

function setBackendStatus(name, state) {
  var dot = $('statusDot');
  var label = $('statusLabel');
  if (!dot || !label) return;

  dot.className = state === 'running' ? 'status-dot online' : 'status-dot';
  dot.style.background = state === 'running' ? '' : 'var(--accent-red)';
  dot.style.boxShadow = state === 'running' ? '' : 'none';
  label.textContent = state === 'running'
    ? (name === 'byok' ? 'BYOK active: OpenAI' : 'Ollama running')
    : (name === 'byok' ? 'BYOK disconnected' : 'Ollama stopped');
}

function disconnectBackend(id) { setBackendStatus(id, 'stopped'); }
function activateModel(name) { alert('Model "' + name + '" activated.'); }
function deleteModel(name) { if (confirm('Delete model "' + name + '" from cache?')) alert('Model would be removed via Ollama CLI.'); }
function toggleModelBrowser() { alert('Model browser would open here.'); }
function saveByokConfig() { alert('BYOK config saved locally.'); }
function addKbRef() { alert('File picker for .md / .txt / .pdf would open here.'); }
function savePrePrompt() { alert('Chat pre-prompt saved.'); }
function activateLicense() { alert('License activation would open here.'); }
function revealInExplorer() { alert('Opens the workspace folder in Windows File Explorer.'); }
function pairNewDevice() { alert('Pairing code would be generated here.'); }
function reimportObsidian() { alert('Obsidian vault reimport would scan changed Markdown files without writing back to the vault.'); }
function connectNotion() { alert('Notion integration would open OAuth, then let you choose pages and databases to import.'); }
function connectGoogleDrive() { alert('Google Drive integration would open OAuth, then let you choose folders for Docs, PDFs, and slides.'); }

function removeKbRef(el) {
  var item = el.closest('.kb-ref-item');
  if (item) item.remove();
}

function deactivateDevice() {
  if (confirm('Deactivate the remote device?')) alert('Remote device deactivated.');
}

function syncNow() {
  var width = 0;
  setImportProgress(width, 'Syncing...');
  var timer = setInterval(function() {
    width += 25;
    setImportProgress(width, 'Syncing...');
    if (width >= 100) {
      clearInterval(timer);
      hideProgress();
    }
  }, 400);
}

function toggleDropdown(id) {
  var menu = $(id);
  if (!menu) return;

  var wasVisible = menu.classList.contains('visible');
  closeAllDropdowns();
  menu.classList.toggle('visible', !wasVisible);
}

document.addEventListener('click', function(e) {
  if (!e.target.closest('.dropdown-wrap')) closeAllDropdowns();
});

document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape' && isNoteListOpen()) {
    closeNoteList();
    e.preventDefault();
  }
});

$$('.quiz-question').forEach(function(question) {
  question.querySelectorAll('.quiz-option input').forEach(function(input) {
    input.addEventListener('change', function() {
      if (!question.classList.contains('answered')) {
        question.querySelector('.quiz-confirm').classList.add('visible');
      }
    });
  });
});

document.documentElement.style.setProperty('--content-scale', '1.1');
openNoteList();
