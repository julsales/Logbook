/* ============================================================
   Logbook Wireframe — JavaScript
   Organized by feature group. All functions are global (onclick).
   Matching wireframe/index.html + wireframe/css/styles.css
   ============================================================ */

/* 1. STATE & CONSTANTS ===================================== */

var hasOpenedNote = false;
var recentNotes = [];
var currentFilter = 'all';
var quizResults = {};
var focusModeActive = false;

/* 2. UTILITIES ============================================= */

function escapeHtml(text) {
  var div = document.createElement('div');
  div.textContent = text;
  return div.innerHTML;
}

function $(id) { return document.getElementById(id); }
function $$(sel) { return document.querySelectorAll(sel); }

function setSidebarActive(item) {
  $$('.nav-item').forEach(function(el) { el.classList.remove('active'); });
  if (item) item.classList.add('active');
}

function hideAllViews() {
  $('emptyState').style.display = 'none';
  $('studyContent').style.display = 'none';
  $('settingsContent').style.display = 'none';
  $('syncContent').style.display = 'none';
  $('generalChatContent').style.display = 'none';
  $('noteContent').style.display = 'none';
  $('flashcardsContent').style.display = 'none';
  $('quizContent').style.display = 'none';
}

/* 3. THEME ================================================= */

function toggleTheme() {
  var h = document.documentElement;
  h.setAttribute('data-theme', h.getAttribute('data-theme') === 'light' ? 'dark' : 'light');
}

/* 4. NOTE LIST OVERLAY ===================================== */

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
  var panel = $('panelGroup');
  if (panel && panel.classList.contains('open')) {
    closeNoteList();
  } else {
    openNoteList();
  }
}

function isNoteListOpen() {
  var panel = $('panelGroup');
  return panel && panel.classList.contains('open');
}

/* 5. NAVIGATION ============================================ */

function showPanels() {
  closeAIDrawer();
  closeAllDropdowns();
  setSidebarActive($('.nav-item[title="Notes"]'));

  $('backBtn').classList.remove('visible');
  $('mainMeta').textContent = 'Select a note to read';

  if (!hasOpenedNote) {
    resetMainView();
    openNoteList();
    return;
  }

  hideAllViews();
  $('studyContent').style.display = 'flex';
  switchView('note');
  openNoteList();
}

function switchView(view) {
  closeAllDropdowns();
  $$('.view-tab').forEach(function(t) {
    t.classList.toggle('active', t.dataset.view === view);
  });

  $('emptyState').style.display = 'none';
  $('noteContent').style.display = view === 'note' ? 'block' : 'none';
  $('flashcardsContent').style.display = view === 'flashcards' ? 'block' : 'none';
  $('quizContent').style.display = view === 'quiz' ? 'block' : 'none';
}

function openSettings() {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  setSidebarActive($('.nav-item[title="Settings"]'));

  $('viewTabs').style.display = 'none';
  $('askAiBtn').style.display = 'none';
  $('backBtn').classList.add('visible');
  $('mainMeta').textContent = 'Settings';

  hideAllViews();
  $('settingsContent').style.display = 'block';
}

function switchToSyncView() {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  setSidebarActive($('.nav-item[title="Sync"]'));

  $('viewTabs').style.display = 'none';
  $('askAiBtn').style.display = 'none';
  $('backBtn').classList.add('visible');
  $('mainMeta').textContent = 'Sync';

  hideAllViews();
  $('syncContent').style.display = 'block';
}

function closeNotes() {
  hasOpenedNote = false;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  resetMainView();
}

function resetMainView() {
  $('viewTabs').style.display = 'none';
  $('askAiBtn').style.display = 'none';
  hideAllViews();
  $('emptyState').style.display = 'flex';
  $('mainMeta').textContent = 'Select a note to read';
  $('backBtn').classList.remove('visible');
  $$('.note-card').forEach(function(c) { c.classList.remove('active'); });
  $$('.view-tab').forEach(function(t) { t.classList.toggle('active', t.dataset.view === 'note'); });
}

/* 6. NOTES ================================================= */

function selectNote(title, cardEl) {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();

  $$('.note-card').forEach(function(c) { c.classList.remove('active'); });
  cardEl.classList.add('active');

  setSidebarActive($('.nav-item[title="Notes"]'));

  // Collapse the note list overlay after selection
  closeNoteList();

  $('viewTabs').style.display = 'inline-flex';
  $('askAiBtn').style.display = 'inline-flex';
  $('emptyState').style.display = 'none';
  $('backBtn').classList.remove('visible');
  $('mainMeta').textContent = 'Last edited Jun 13';

  hideAllViews();
  $('studyContent').style.display = 'flex';
  switchView('note');
  $('noteTitle').textContent = title;
  $('notePath').textContent = 'Biology / Cell Biology — imported from Obsidian';

  var preview = cardEl.querySelector('.note-card-preview');
  var meta = cardEl.querySelector('.note-card-meta');
  recentNotes = recentNotes.filter(function(n) { return n.title !== title; });
  recentNotes.unshift({
    title: title,
    preview: preview ? preview.textContent : '',
    meta: meta ? meta.textContent : '',
    openedAt: Date.now()
  });
  if (recentNotes.length > 50) recentNotes.pop();
  if (currentFilter === 'recent') renderRecentList();
}

function openRecentNote(item, cardEl) {
  selectNote(item.title, cardEl || document.createElement('div'));
}

function newNote() {
  var title = prompt('New note title:', 'Untitled');
  if (!title) return;
  var treeDefault = $('treeDefault');
  var card = document.createElement('div');
  card.className = 'note-card';
  card.innerHTML =
    '<div class="note-card-title">' + escapeHtml(title) + '</div>' +
    '<div class="note-card-preview">Start writing&hellip;</div>' +
    '<div class="note-card-meta"><span>Just now</span><span>&#183;</span><span>0 cards</span></div>';
  card.onclick = function() { selectNote(title, card); };
  if (treeDefault) treeDefault.insertBefore(card, treeDefault.firstChild);
  selectNote(title, card);
}

function addTag() {
  var tag = prompt('Tag name:');
  if (!tag) return;
  var editor = $('tagEditor');
  if (!editor) return;
  var chip = document.createElement('span');
  chip.className = 'tag-chip';
  chip.innerHTML = escapeHtml(tag) + ' <span class="tag-remove" onclick="this.parentElement.remove()">&#x2715;</span>';
  var addBtn = editor.querySelector('.tag-add-btn');
  if (addBtn) editor.insertBefore(chip, addBtn);
  else editor.appendChild(chip);
}

/* 7. SUBJECT TREE ========================================== */

function toggleBranch(el) {
  var branch = el.closest ? el.closest('.tree-branch') : el.parentElement;
  if (!branch) return;
  var isExpanded = branch.classList.toggle('expanded');
  var chevron = el.querySelector('.tree-chevron');
  if (chevron) chevron.classList.toggle('open', isExpanded);
}

function selectChildSubject(name, el) {
  resetMainView();
  openNoteList();
}

function setFilter(filter) {
  currentFilter = filter;
  $('chipAll').classList.toggle('active', filter === 'all');
  $('chipCards').classList.toggle('active', filter === 'cards');
  $('chipRecent').classList.toggle('active', filter === 'recent');

  if (filter === 'recent') {
    $('treeDefault').style.display = 'none';
    $('treeRecent').style.display = 'block';
    renderRecentList();
  } else {
    $('treeDefault').style.display = 'block';
    $('treeRecent').style.display = 'none';
  }
}

function renderRecentList() {
  var list = $('treeRecent');
  list.innerHTML = '';

  if (recentNotes.length === 0) {
    list.innerHTML = '<div class="hint-empty">No notes opened yet.</div>';
    return;
  }

  var now = Date.now();
  var HOUR = 60 * 60 * 1000;
  var groups = [
    { label: 'opened less than an hour ago', max: HOUR },
    { label: 'opened less than two hours ago', max: 2 * HOUR },
    { label: 'opened today', max: 24 * HOUR },
    { label: 'opened this week', max: 7 * 24 * HOUR }
  ];
  var prevMax = 0;

  groups.forEach(function(group) {
    var items = recentNotes.filter(function(n) {
      var age = now - n.openedAt;
      return age >= prevMax && age < group.max;
    });
    prevMax = group.max;
    if (items.length === 0) return;

    var groupEl = document.createElement('div');
    groupEl.className = 'recent-group';
    var labelEl = document.createElement('div');
    labelEl.className = 'recent-group-label';
    labelEl.textContent = group.label;
    groupEl.appendChild(labelEl);

    items.forEach(function(item) {
      var card = document.createElement('div');
      card.className = 'note-card';
      card.innerHTML =
        '<div class="note-card-title">' + escapeHtml(item.title) + '</div>' +
        '<div class="note-card-preview">' + escapeHtml(item.preview) + '</div>' +
        '<div class="note-card-meta">' + escapeHtml(item.meta) + '</div>';
      card.onclick = function() { openRecentNote(item, card); };
      groupEl.appendChild(card);
    });

    list.appendChild(groupEl);
  });
}

/* 8. CONTENT SCALING ====================================== */

function getContentScale() {
  var scale = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--content-scale'));
  return isNaN(scale) ? 1 : scale;
}

function setContentScale(value) {
  document.documentElement.style.setProperty('--content-scale', value);
  var preview = $('fontPreview');
  if (preview) preview.style.fontSize = (1.125 * value) + 'rem';
  var slider = $('fontSizeSlider');
  if (slider && slider.value !== value) slider.value = value;
}

/* 9. QUIZ ================================================== */

(function initQuiz() {
  $$('.quiz-question').forEach(function(question) {
    var options = question.querySelectorAll('.quiz-option input');
    options.forEach(function(input) {
      input.addEventListener('change', function() {
        if (!question.classList.contains('answered')) {
          question.querySelector('.quiz-confirm').classList.add('visible');
        }
      });
    });
  });
})();

function confirmAnswer(btn) {
  var question = btn.closest('.quiz-question');
  var questionId = question.getAttribute('data-question');
  var selectedOption = question.querySelector('.quiz-option input:checked');
  if (!selectedOption) return;

  var selectedLabel = selectedOption.closest('.quiz-option');
  var isCorrect = selectedLabel.getAttribute('data-correct') === 'true';

  question.classList.add('answered');
  quizResults[questionId] = {
    correct: isCorrect,
    focus: question.getAttribute('data-focus')
  };

  question.querySelectorAll('.quiz-option').forEach(function(option) {
    option.classList.add('locked');
    var input = option.querySelector('input');
    if (input) input.disabled = true;
  });

  if (isCorrect) {
    selectedLabel.classList.add('correct');
  } else {
    selectedLabel.classList.add('incorrect');
    var correctOption = question.querySelector('.quiz-option[data-correct="true"]');
    if (correctOption) correctOption.classList.add('reveal');
  }

  btn.classList.remove('visible');
  checkQuizComplete();
}

function checkQuizComplete() {
  var questions = $$('.quiz-question');
  var answered = $$('.quiz-question.answered');
  if (questions.length === answered.length) {
    updateQuizSummary();
    $('quizSummary').classList.add('visible');
  }
}

function updateQuizSummary() {
  var total = Object.keys(quizResults).length;
  var correct = Object.values(quizResults).filter(function(r) { return r.correct; }).length;
  $('quizScore').textContent = correct + ' / ' + total + ' correct';
}

function redoQuiz() {
  quizResults = {};
  focusModeActive = false;

  $$('.quiz-question').forEach(function(question) {
    question.classList.remove('answered');
    question.querySelectorAll('.quiz-option').forEach(function(option) {
      option.classList.remove('correct', 'incorrect', 'reveal', 'locked');
      var input = option.querySelector('input');
      if (input) { input.disabled = false; input.checked = false; }
    });
    question.querySelector('.quiz-confirm').classList.remove('visible');
  });

  $('quizSummary').classList.remove('visible');
  clearFocusMarks();
}

function clearFlashcardMarks() {
  focusModeActive = false;
  clearFocusMarks();
}

function clearFocusMarks() {
  $$('#noteContent [data-focus]').forEach(function(el) { el.classList.remove('highlight'); });
  $$('.flashcard').forEach(function(card) { card.classList.remove('marked'); });
  $$('.flashcard-focus-hint').forEach(function(hint) { hint.classList.remove('visible'); });
  var clearWrap = $('flashcardClear');
  if (clearWrap) clearWrap.closest('.flashcard-clear-wrapper').classList.remove('visible');
}

function focusOnWrongs() {
  var wrongFocusKeys = [];
  Object.keys(quizResults).forEach(function(key) {
    if (!quizResults[key].correct && quizResults[key].focus) {
      wrongFocusKeys.push(quizResults[key].focus);
    }
  });
  if (wrongFocusKeys.length === 0) return;

  focusModeActive = true;

  $$('#noteContent [data-focus]').forEach(function(el) {
    if (wrongFocusKeys.indexOf(el.getAttribute('data-focus')) !== -1) {
      el.classList.add('highlight');
    }
  });

  $$('.flashcard').forEach(function(card) {
    var focus = card.getAttribute('data-focus');
    if (focus && wrongFocusKeys.indexOf(focus) !== -1) {
      card.classList.add('marked');
    } else {
      card.classList.remove('marked');
    }
  });

  $$('.flashcard-focus-hint').forEach(function(hint) { hint.classList.add('visible'); });
  var clearWrap = $('flashcardClear');
  if (clearWrap) clearWrap.closest('.flashcard-clear-wrapper').classList.add('visible');

  switchView('note');
  $$('.view-tab').forEach(function(t) { t.classList.toggle('active', t.dataset.view === 'note'); });
}

function regenerateQuiz() {
  if (confirm('Regenerate quiz? This replaces all current questions with newly generated ones.')) {
    redoQuiz();
    alert('Quiz regeneration would call the AI backend to generate new questions from the current note.\nIn Phase 1, this is a placeholder.');
  }
}

/* 10. AI — NOTE CHAT DRAWER + GENERAL CHAT PAGE ============ */

function openNoteChat() {
  var drawer = $('aiDrawer');
  if (drawer) drawer.classList.add('open');
  var input = $('aiDrawerInput');
  if (input) setTimeout(function() { input.focus(); }, 150);
}

function closeAIDrawer() {
  var drawer = $('aiDrawer');
  if (drawer) drawer.classList.remove('open');
}

function sendNoteChat() {
  var input = $('aiDrawerInput');
  if (!input) return;
  var text = input.value.trim();
  if (!text) return;
  input.value = '';

  var empty = $('aiDrawerEmpty');
  if (empty) empty.style.display = 'none';

  var msgs = $('aiDrawerMessages');
  if (!msgs) return;

  var userMsg = document.createElement('div');
  userMsg.className = 'chat-message user';
  userMsg.innerHTML = '<div class="bubble">' + escapeHtml(text) + '</div>';
  msgs.appendChild(userMsg);

  setTimeout(function() {
    var aiMsg = document.createElement('div');
    aiMsg.className = 'chat-message';
    var response = 'Based on this note, the electron transport chain creates a proton gradient across the inner mitochondrial membrane. Complex IV (cytochrome c oxidase) is the final step, reducing O₂ to H₂O.';
    var citations = '<div class="citation-row"><span class="citation-chip note">№ Mitochondria</span></div>';
    aiMsg.innerHTML = '<div class="bubble">' + escapeHtml(response) + '</div>' + citations;
    msgs.appendChild(aiMsg);
    var body = $('aiDrawerBody');
    if (body) body.scrollTop = body.scrollHeight;
  }, 600);
}

function switchToGeneralChat() {
  hasOpenedNote = true;
  closeAIDrawer();
  closeAllDropdowns();
  closeNoteList();
  setSidebarActive($('.nav-item[title="General Chat"]'));

  $('viewTabs').style.display = 'none';
  $('askAiBtn').style.display = 'none';
  $('backBtn').classList.add('visible');
  $('mainMeta').textContent = 'General Chat';

  hideAllViews();
  $('generalChatContent').style.display = 'flex';
  var input = $('generalChatInput');
  if (input) setTimeout(function() { input.focus(); }, 50);
}

function sendGeneralChat() {
  var input = $('generalChatInput');
  if (!input) return;
  var text = input.value.trim();
  if (!text) return;
  input.value = '';

  var msgs = $('generalChatMessages');
  if (!msgs) return;
  var empty = msgs.querySelector('.ai-drawer-empty');
  if (empty) empty.remove();

  var userMsg = document.createElement('div');
  userMsg.className = 'chat-message user';
  userMsg.innerHTML = '<div class="bubble">' + escapeHtml(text) + '</div>';
  msgs.appendChild(userMsg);

  setTimeout(function() {
    var aiMsg = document.createElement('div');
    aiMsg.className = 'chat-message';
    var response = 'Found references in 3 notes: "Mitochondria & Cellular Respiration", "Plasma Membrane Structure", and supplemental "textbook-chapter-5.md".';
    var citations = '<div class="citation-row"><span class="citation-chip note">№ Mitochondria</span><span class="citation-chip note">№ Plasma Membrane</span><span class="citation-chip kb">№ textbook-ch5</span></div>';
    aiMsg.innerHTML = '<div class="bubble">' + escapeHtml(response) + '</div>' + citations;
    msgs.appendChild(aiMsg);
    aiMsg.scrollIntoView({ behavior: 'smooth' });
  }, 600);
}

/* 11. IMPORT / EXPORT ===================================== */

function openImportMenu(type) {
  closeAllDropdowns();
  var labels = { obsidian: 'Obsidian vault', pdf: 'PDF file', txt: 'TXT file' };
  var label = labels[type] || 'files';
  setImportProgress(0, 'Scanning ' + label + '...');
  setTimeout(function() { setImportProgress(35, 'Importing ' + label + '...'); }, 600);
  setTimeout(function() { setImportProgress(70, 'Processing ' + label + '...'); }, 1400);
  setTimeout(function() { setImportProgress(100, 'Done importing ' + label); }, 2200);
  setTimeout(function() { hideProgress(); }, 3000);
}

function setImportProgress(pct, label) {
  var strip = $('progressStrip');
  var fill = $('progressFill');
  var labelEl = $('progressLabel');
  if (strip) strip.classList.add('visible');
  if (fill) fill.style.width = pct + '%';
  if (labelEl) labelEl.textContent = label;
}

function hideProgress() {
  var strip = $('progressStrip');
  if (strip) strip.classList.remove('visible');
}

function cancelProgress() {
  hideProgress();
}

function exportNote(format) {
  closeAllDropdowns();
  var labels = {
    markdown: 'Markdown (.md)',
    txt: 'Plain text (.txt)',
    json: 'JSON (.json)',
    anki: 'Anki (.apkg)',
    pdf: 'PDF (.pdf)'
  };
  alert('Export as ' + (labels[format] || format) +
    '\n\nIn Phase 1, this calls the Go backend to write the current note to a user-chosen directory.');
}

/* 12. WORKSPACE ONBOARDING ================================ */

function showOnboarding() {
  closeAllDropdowns();
  var overlay = $('onboardingOverlay');
  if (overlay) overlay.classList.add('visible');
}

function hideOnboarding() {
  var overlay = $('onboardingOverlay');
  if (overlay) overlay.classList.remove('visible');
}

function createWorkspace() {
  alert('Workspace creation:\n\nName + folder path prompt would open here.\nIn Phase 1, this calls the Go backend to create SQLite DB at the chosen path.');
  hideOnboarding();
}

function openExistingWorkspace() {
  alert('Open workspace:\n\nFolder picker dialog would open here.\nSelect a Logbook workspace folder with logbook.db.');
}

/* 13. SETTINGS HANDLERS =================================== */

function setBackendStatus(name, state) {
  var dot = $('statusDot');
  var label = $('statusLabel');
  if (!dot || !label) return;
  if (state === 'running') {
    dot.className = 'status-dot online';
    dot.style.background = '';
    dot.style.boxShadow = '';
    if (name === 'ollama') label.textContent = 'Ollama running';
    else if (name === 'byok') label.textContent = 'BYOK active: OpenAI';
  } else if (state === 'stopped') {
    dot.className = 'status-dot';
    dot.style.background = 'var(--accent-red)';
    dot.style.boxShadow = 'none';
    if (name === 'ollama') label.textContent = 'Ollama stopped';
    else if (name === 'byok') label.textContent = 'BYOK disconnected';
  } else if (state === 'none') {
    dot.className = 'status-dot';
    dot.style.background = 'var(--accent-red)';
    dot.style.boxShadow = 'none';
    label.textContent = 'No AI backend';
  }
}

function disconnectBackend(id) {
  if (id === 'ollama') setBackendStatus('ollama', 'stopped');
  else setBackendStatus('byok', 'stopped');
}

function activateModel(name) {
  alert('Model "' + name + '" activated. Previous cached outputs will be preserved until regenerated.');
}

function deleteModel(name) {
  if (confirm('Delete model "' + name + '" from cache? This frees disk space.')) {
    alert('Model "' + name + '" would be removed via Ollama CLI.');
  }
}

function toggleModelBrowser() {
  alert('Model browser:\n\nShows available Ollama models filtered by VRAM compatibility, with download button and progress per model.');
}

function saveByokConfig() {
  alert('BYOK config saved. API key stored locally and never sent to Logbook servers.');
}

function addKbRef() {
  alert('Add supplemental reference:\n\nFile picker for .md / .txt / .pdf. Added files are indexed for General Chat only and do not appear in the note list.');
}

function removeKbRef(el) {
  var item = el.closest('.kb-ref-item');
  if (!item) return;
  item.remove();
  var list = $('kbRefList');
  var items = list ? list.querySelectorAll('.kb-ref-item') : [];
  var empty = $('kbRefEmpty');
  if (empty) empty.style.display = items.length === 0 ? 'block' : 'none';
}

function savePrePrompt() {
  alert('Chat pre-prompt saved. Applies to AI chat only — does not affect summaries, flashcards, or quizzes.');
}

function activateLicense() {
  alert('License activation:\n\nEnter your email to receive or validate a Pro license key. License stored locally and verified weekly.');
}

function deactivateDevice() {
  if (confirm('Deactivate the remote device? This frees one activation slot.')) {
    alert('Remote device deactivated. 1 of 2 activations now used.');
  }
}

function revealInExplorer() {
  alert('Reveal in Explorer:\n\nOpens the workspace folder in Windows File Explorer.');
}

/* 14. SYNC HANDLERS ======================================= */

function pairNewDevice() {
  alert('Pair new device:\n\nA pairing code would be generated and displayed. Enter it on your other device running Logbook to establish the P2P connection.');
}

function syncNow() {
  var strip = $('progressStrip');
  var fill = $('progressFill');
  var label = $('progressLabel');
  if (strip) strip.classList.add('visible');
  if (fill) fill.style.width = '0%';
  if (label) label.textContent = 'Syncing...';
  var w = 0;
  var iv = setInterval(function() {
    w += 25;
    if (fill) fill.style.width = w + '%';
    if (w >= 100) { clearInterval(iv); hideProgress(); }
  }, 400);
}

/* 15. DROPDOWN MENUS ====================================== */

function toggleDropdown(id) {
  var menu = $(id);
  if (!menu) return;
  var isVisible = menu.classList.contains('visible');
  closeAllDropdowns();
  if (!isVisible) menu.classList.add('visible');
}

function closeAllDropdowns() {
  $$('.dropdown-menu').forEach(function(m) { m.classList.remove('visible'); });
}

document.addEventListener('click', function(e) {
  if (!e.target.closest('.dropdown-wrap')) closeAllDropdowns();
});

/* 16. KEYBOARD SHORTCUTS ================================== */

document.addEventListener('keydown', function(e) {
  // Escape closes the note list overlay
  if (e.key === 'Escape') {
    if (isNoteListOpen()) {
      closeNoteList();
      e.preventDefault();
    }
  }
});

/* 17. INIT ================================================= */

(function init() {
  document.documentElement.style.setProperty('--content-scale', '1.1');
  var slider = $('fontSizeSlider');
  if (slider) slider.value = '1.1';
  var preview = $('fontPreview');
  if (preview) preview.style.fontSize = (1.125 * 1.1) + 'rem';

  // Start with note list open so user can see the notes
  openNoteList();
})();
