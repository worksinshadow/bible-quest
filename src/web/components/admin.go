package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

// adminScript drives the game-data tools: it lists the stored entries of the
// selected category, renders an add/edit form per category, and saves through
// the admin API (POST to add, PUT to update).
const adminScript = `(function () {
  var notice = document.getElementById('admin-notice');
  var tools = document.getElementById('admin-tools');
  var categorySelect = document.getElementById('admin-category');
  var entriesList = document.getElementById('admin-entries-list');
  var formTitle = document.getElementById('admin-form-title');
  var form = document.getElementById('admin-form');
  var fields = document.getElementById('admin-form-fields');
  var saveBtn = document.getElementById('admin-save');
  var resetBtn = document.getElementById('admin-reset');
  var feedback = document.getElementById('admin-feedback');
  var usersPanel = document.getElementById('admin-users-panel');
  var usersList = document.getElementById('admin-users-list');
  var userSearchForm = document.getElementById('admin-user-search-form');
  var userSearch = document.getElementById('admin-user-search');
  var usersFeedback = document.getElementById('admin-users-feedback');
  if (!notice || !tools || !categorySelect || !entriesList || !formTitle || !form || !fields || !saveBtn || !resetBtn || !feedback) return;

  var DIFFICULTIES = ['easy', 'medium', 'hard'];
  var current = { entries: [], editing: '' };
  var session = { username: '', isAdmin: false };
  var userSearchTimer = 0;

  function label(value) {
    var text = String(value || '');
    return text.charAt(0).toUpperCase() + text.slice(1);
  }

  function setFeedback(message, state) {
    feedback.textContent = message;
    feedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  function escapeHTML(value) {
    return String(value == null ? '' : value)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }

  // ---------------------------------------------------------------------
  // Category configuration. Each category lists its form fields, how an
  // entry is mapped onto the form, and how flat form values become the
  // JSON payload the admin API accepts.
  // ---------------------------------------------------------------------

  var CATEGORIES = {
    quiz: {
      title: 'Bible Quiz',
      listKey: 'prompt',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'prompt', label: 'Prompt', type: 'textarea', required: true },
        { key: 'choices', label: 'Choices', type: 'stringlist', required: true },
        { key: 'answer', label: 'Correct choice', type: 'choice-answer', from: 'choices' },
        { key: 'reference', label: 'Reference', type: 'text', required: true }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, prompt: values.prompt,
          choices: values.choices, answer: values.answer, reference: values.reference
        };
      }
    },
    'one-word': {
      title: 'One Word',
      listKey: 'word',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'word', label: 'Clue word', type: 'text', required: true },
        { key: 'kind', label: 'Kind', type: 'select', options: ['character', 'book'] },
        { key: 'answer', label: 'Answer', type: 'text', required: true },
        { key: 'aliases', label: 'Accepted aliases', type: 'stringlist' },
        { key: 'reference', label: 'Reference', type: 'text', required: true }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, word: values.word, kind: values.kind,
          answer: values.answer, aliases: values.aliases, reference: values.reference
        };
      }
    },
    'guess-the-mistake': {
      title: 'Guess the Mistake',
      listKey: 'reference',
      prepare: function (entry) {
        if (!entry) return null;
        var texts = entry.texts || {};
        var mistakes = entry.mistakes || {};
        return Object.assign({}, entry, {
          'text-easy': texts.easy || '',
          'text-medium': texts.medium || '',
          'text-hard': texts.hard || '',
          'mistakes-easy': mistakes.easy || null,
          'mistakes-medium': mistakes.medium || null,
          'mistakes-hard': mistakes.hard || null
        });
      },
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'reference', label: 'Reference', type: 'text', required: true },
        { key: 'text-easy', label: 'Easy text (NIV)', type: 'textarea', required: true },
        { key: 'text-medium', label: 'Medium text (NLT)', type: 'textarea', required: true },
        { key: 'text-hard', label: 'Hard text (KJV)', type: 'textarea', required: true },
        { key: 'mistakes-easy', label: 'Easy mistakes (correct phrase, then the wrong phrase)', type: 'pairlist' },
        { key: 'mistakes-medium', label: 'Medium mistakes', type: 'pairlist' },
        { key: 'mistakes-hard', label: 'Hard mistakes', type: 'pairlist' }
      ],
      build: function (values) {
        return {
          id: values.id,
          reference: values.reference,
          texts: { easy: values['text-easy'], medium: values['text-medium'], hard: values['text-hard'] },
          mistakes: {
            easy: values['mistakes-easy'],
            medium: values['mistakes-medium'],
            hard: values['mistakes-hard']
          }
        };
      }
    },
    'cap-or-scripture': {
      title: 'Cap or Scripture',
      listKey: 'text',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'text', label: 'Passage text', type: 'textarea', required: true },
        { key: 'scripture', label: 'This passage is real Scripture', type: 'checkbox' },
        { key: 'reference', label: 'Reference (scripture rounds)', type: 'text' },
        { key: 'choices', label: 'Choices', type: 'stringlist', required: true },
        { key: 'explanation', label: 'Explanation (cap rounds)', type: 'textarea' }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, reference: values.reference, text: values.text,
          scripture: values.scripture, choices: values.choices, explanation: values.explanation
        };
      }
    },
    'who-said': {
      title: 'Who Said This Line?',
      listKey: 'line',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'line', label: 'Line', type: 'textarea', required: true },
        { key: 'choices', label: 'Choices', type: 'stringlist', required: true },
        { key: 'answer', label: 'Correct choice', type: 'choice-answer', from: 'choices' },
        { key: 'reference', label: 'Reference', type: 'text', required: true }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, line: values.line,
          choices: values.choices, answer: values.answer, reference: values.reference
        };
      }
    },
    crossword: {
      title: 'Crossword',
      listKey: 'title',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'title', label: 'Title', type: 'text', required: true },
        { key: 'reference', label: 'Reference', type: 'text', required: true },
        { key: 'size', label: 'Grid size (0 uses the difficulty default)', type: 'number' },
        {
          key: 'grid', label: 'Grid', type: 'grid', required: true,
          help: 'Click a cell and type a letter; the cursor moves on for you. An empty cell is a blocked square. Pick Block or _ and click or drag to paint, and press Backspace to empty a cell again.'
        },
        { key: 'clues', label: 'Clues', type: 'cluelist', required: true }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, title: values.title, reference: values.reference,
          size: values.size, grid: values.grid, clues: values.clues
        };
      }
    },
    'word-hunt': {
      title: 'Word Hunt',
      listKey: 'title',
      fields: [
        { key: 'id', label: 'Id', type: 'text', required: true },
        { key: 'difficulty', label: 'Difficulty', type: 'select', options: DIFFICULTIES },
        { key: 'title', label: 'Title', type: 'text', required: true },
        { key: 'size', label: 'Grid size (0 uses the difficulty default)', type: 'number' },
        {
          key: 'grid', label: 'Grid', type: 'grid', required: true,
          help: 'Click a cell and type the letters of the hidden words; the cursor moves on for you. An empty cell is a filler square. Pick Blank and click or drag to mark filler cells.'
        },
        { key: 'words', label: 'Hidden words', type: 'cluelist', required: true }
      ],
      build: function (values) {
        return {
          id: values.id, difficulty: values.difficulty, title: values.title,
          size: values.size, grid: values.grid, words: values.words
        };
      }
    }
  };

  // ---------------------------------------------------------------------
  // Form rendering
  // ---------------------------------------------------------------------

  function listRowHTML(key, value) {
    return '<div class="admin-list-row">' +
      '<input class="auth-input" data-list-item="' + key + '" type="text" value="' + escapeHTML(value) + '">' +
      '<button type="button" class="admin-remove" data-remove-list="' + key + '" title="Remove">X</button>' +
      '</div>';
  }

  function pairRowHTML(key, correct, wrong) {
    return '<div class="admin-list-row">' +
      '<input class="auth-input" data-pair-correct="' + key + '" type="text" placeholder="Correct phrase" value="' + escapeHTML(correct) + '">' +
      '<input class="auth-input" data-pair-wrong="' + key + '" type="text" placeholder="Wrong phrase" value="' + escapeHTML(wrong) + '">' +
      '<button type="button" class="admin-remove" data-remove-pair="' + key + '" title="Remove">X</button>' +
      '</div>';
  }

  function clueRowHTML(key, clue) {
    clue = clue || {};
    return '<div class="admin-list-row admin-clue-row">' +
      '<input class="auth-input" data-clue-answer="' + key + '" type="text" placeholder="Answer" value="' + escapeHTML(clue.answer) + '">' +
      '<input class="auth-input" data-clue-clue="' + key + '" type="text" placeholder="Clue" value="' + escapeHTML(clue.clue) + '">' +
      '<input class="auth-input" data-clue-reference="' + key + '" type="text" placeholder="Reference" value="' + escapeHTML(clue.reference) + '">' +
      '<button type="button" class="admin-remove" data-remove-clue="' + key + '" title="Remove">X</button>' +
      '</div>';
  }

  // ---------------------------------------------------------------------
  // Grid editor for crossword and word hunt puzzles
  // ---------------------------------------------------------------------

  // Cell states: '' is an empty cell (a blocked square for crosswords, a
  // filler square for word hunts), '_' is a crossword space divider, and a
  // letter is an answer square. The states submit exactly as the API expects.
  var GRID_DEFAULTS = {
    crossword: { easy: 9, medium: 11, hard: 15 },
    'word-hunt': { easy: 8, medium: 10, hard: 12 }
  };
  var MAX_GRID = 21;

  var gridEditors = {};
  var gridDrag = null;

  function gridDefaultSize(category, difficulty) {
    var defaults = GRID_DEFAULTS[category] || {};
    return defaults[difficulty] || 0;
  }

  function effectiveGridSize(category) {
    var size = 0;
    var sizeInput = fields.querySelector('[data-field="size"]');
    if (sizeInput) size = parseInt(sizeInput.value, 10) || 0;
    if (size <= 0) {
      var difficultySelect = fields.querySelector('[data-field="difficulty"]');
      var difficulty = difficultySelect ? difficultySelect.value : 'easy';
      size = gridDefaultSize(category, difficulty);
    }
    if (size > MAX_GRID) size = MAX_GRID;
    return size;
  }

  // makeGridState builds editor state from a stored grid (or from older
  // editor state when resizing), copying overlapping cells and filling the
  // rest with the category's empty state.
  function makeGridState(category, rows, cols, source) {
    var state = [];
    for (var r = 0; r < rows; r++) {
      var row = [];
      for (var c = 0; c < cols; c++) {
        var raw = (Array.isArray(source) && Array.isArray(source[r])) ? source[r][c] : undefined;
        var value = '';
        if (raw === '_') {
          value = category === 'crossword' ? '_' : '';
        } else if (typeof raw === 'string' && raw.trim() !== '') {
          value = raw.trim().toUpperCase().charAt(0);
        }
        row.push(value);
      }
      state.push(row);
    }
    return state;
  }

  function initGridEditor(key, category, source) {
    var size = effectiveGridSize(category);
    gridEditors[key] = {
      key: key,
      category: category,
      size: size,
      tool: 'letter',
      state: makeGridState(category, size, size, source ? source.grid : null),
      cellEls: []
    };
    renderGridToolbar(key);
    renderGridCells(key);
  }

  function setupGridEditors(spec, source) {
    gridEditors = {};
    var category = categorySelect.value;
    spec.fields.forEach(function (field) {
      if (field.type === 'grid') initGridEditor(field.key, category, source);
    });
  }

  function renderGridToolbar(key) {
    var editor = gridEditors[key];
    var toolbar = fields.querySelector('[data-grid-toolbar="' + key + '"]');
    if (!editor || !toolbar) return;

    var tools = editor.category === 'crossword'
      ? [['letter', 'Letter'], ['block', 'Block'], ['divider', '_']]
      : [['letter', 'Letter'], ['blank', 'Blank']];

    toolbar.innerHTML = '';
    tools.forEach(function (tool) {
      var button = document.createElement('button');
      button.type = 'button';
      button.className = 'admin-tool' + (editor.tool === tool[0] ? ' is-active' : '');
      button.setAttribute('data-grid-tool', key);
      button.setAttribute('data-tool-name', tool[0]);
      button.textContent = tool[1];
      toolbar.appendChild(button);
    });
  }

  function renderGridCells(key) {
    var editor = gridEditors[key];
    var container = fields.querySelector('[data-grid-cells="' + key + '"]');
    if (!editor || !container) return;

    container.innerHTML = '';
    container.style.setProperty('--cols', String(editor.size));
    editor.cellEls = [];

    for (var r = 0; r < editor.size; r++) {
      var rowEls = [];
      for (var c = 0; c < editor.size; c++) {
        (function (row, col) {
          var cell = document.createElement('div');
          cell.className = 'admin-grid-cell';
          cell.setAttribute('data-row', String(row));
          cell.setAttribute('data-col', String(col));

          var input = document.createElement('input');
          input.className = 'admin-grid-input';
          input.type = 'text';
          input.maxLength = 1;
          input.autocomplete = 'off';
          input.autocapitalize = 'characters';
          input.spellcheck = false;
          input.setAttribute('inputmode', 'text');
          input.setAttribute('aria-label', 'Row ' + (row + 1) + ', column ' + (col + 1));
          input.addEventListener('input', function (event) { onGridInput(event, key, row, col); });
          input.addEventListener('keydown', function (event) { onGridKeydown(event, key, row, col); });
          cell.addEventListener('pointerdown', function (event) { onGridPointerDown(event, key, row, col); });

          cell.appendChild(input);
          container.appendChild(cell);
          rowEls.push({ cell: cell, input: input });
        })(r, c);
      }
      editor.cellEls.push(rowEls);
    }

    for (var rr = 0; rr < editor.size; rr++) {
      for (var cc = 0; cc < editor.size; cc++) {
        applyCellState(key, rr, cc);
      }
    }
  }

  function applyCellState(key, r, c) {
    var editor = gridEditors[key];
    if (!editor || !editor.cellEls[r] || !editor.cellEls[r][c]) return;

    var value = editor.state[r][c];
    var pair = editor.cellEls[r][c];
    pair.cell.classList.remove('is-block', 'is-blank', 'is-divider');
    if (value === '_') {
      pair.cell.classList.add('is-divider');
    } else if (value === '') {
      pair.cell.classList.add(editor.category === 'crossword' ? 'is-block' : 'is-blank');
    }
    pair.input.value = (value === '_' || value === '') ? '' : value;
  }

  function setGridState(key, r, c, value) {
    var editor = gridEditors[key];
    if (!editor || !editor.state[r] || editor.state[r][c] === undefined) return;
    editor.state[r][c] = value;
    applyCellState(key, r, c);
  }

  function onGridPointerDown(event, key, r, c) {
    var editor = gridEditors[key];
    if (!editor || editor.tool === 'letter') return;
    if (event.pointerType === 'mouse' && event.button !== 0) return;

    var value = editor.tool === 'divider' ? '_' : '';
    setGridState(key, r, c, value);
    gridDrag = { key: key, value: value };
    event.preventDefault();
  }

  function onGridInput(event, key, r, c) {
    var editor = gridEditors[key];
    if (!editor) return;

    var input = event.target;
    var typed = String(input.value || '').toUpperCase();
    var letter = '';
    for (var i = 0; i < typed.length; i++) {
      var ch = typed.charAt(i);
      if (ch >= 'A' && ch <= 'Z') letter = ch;
    }
    input.value = letter;

    if (letter) {
      editor.state[r][c] = letter;
      applyCellState(key, r, c);
      advanceGridFocus(key, r, c);
    } else {
      // Emptied cells become blocked (crossword) or filler (word hunt).
      editor.state[r][c] = '';
      applyCellState(key, r, c);
    }
  }

  function onGridKeydown(event, key, r, c) {
    // Enter must never submit the whole admin form from inside the grid.
    if (event.key === 'Enter') {
      event.preventDefault();
      advanceGridFocus(key, r, c);
    }
  }

  function advanceGridFocus(key, r, c) {
    var editor = gridEditors[key];
    if (!editor) return;

    var nextRow = r;
    var nextCol = c + 1;
    if (nextCol >= editor.size) {
      nextRow = r + 1;
      nextCol = 0;
    }
    if (nextRow >= editor.size || !editor.cellEls[nextRow] || !editor.cellEls[nextRow][nextCol]) return;
    editor.cellEls[nextRow][nextCol].input.focus();
  }

  function rebuildGridEditor(key) {
    var editor = gridEditors[key];
    if (!editor) return;

    var newSize = effectiveGridSize(editor.category);
    if (newSize === editor.size) return;

    var oldState = editor.state;
    editor.size = newSize;
    editor.state = makeGridState(editor.category, newSize, newSize, oldState);
    renderGridCells(key);
  }

  function fieldHTML(spec, entry) {
    var value = entry ? entry[spec.key] : undefined;
    var required = spec.required ? ' required' : '';
    var head = '<div class="auth-field">' +
      '<label class="auth-label" for="admin-field-' + escapeHTML(spec.key) + '">' + escapeHTML(spec.label) + '</label>';
    var control;

    switch (spec.type) {
      case 'text':
      case 'number':
        control = '<input class="auth-input" id="admin-field-' + escapeHTML(spec.key) + '" data-field="' + escapeHTML(spec.key) + '"' +
          ' type="' + (spec.type === 'number' ? 'number' : 'text') + '" value="' + escapeHTML(value == null ? '' : value) + '"' + required + '>';
        break;
      case 'textarea':
        control = '<textarea class="auth-input" id="admin-field-' + escapeHTML(spec.key) + '" data-field="' + escapeHTML(spec.key) + '" rows="4"' + required + '>' +
          escapeHTML(value == null ? '' : value) + '</textarea>';
        break;
      case 'select':
        var options = '';
        (spec.options || []).forEach(function (option) {
          var selected = String(value || spec.options[0]) === option ? ' selected' : '';
          options += '<option value="' + escapeHTML(option) + '"' + selected + '>' + escapeHTML(label(option)) + '</option>';
        });
        control = '<select class="auth-input" id="admin-field-' + escapeHTML(spec.key) + '" data-field="' + escapeHTML(spec.key) + '">' + options + '</select>';
        break;
      case 'checkbox':
        control = '<label class="admin-check"><input type="checkbox" id="admin-field-' + escapeHTML(spec.key) + '" data-field="' + escapeHTML(spec.key) + '"' +
          (value ? ' checked' : '') + '> <span>Yes</span></label>';
        break;
      case 'stringlist':
        var items = Array.isArray(value) ? value : ['', ''];
        control = '<div class="admin-list" data-list="' + escapeHTML(spec.key) + '">' +
          items.map(function (item) { return listRowHTML(spec.key, item); }).join('') +
          '<button type="button" class="pixel-button admin-add" data-add="' + escapeHTML(spec.key) + '">+ Add</button></div>';
        break;
      case 'choice-answer':
        control = '<select class="auth-input" id="admin-field-' + escapeHTML(spec.key) + '" data-field="' + escapeHTML(spec.key) +
          '" data-answer-from="' + escapeHTML(spec.from) + '"></select>';
        break;
      case 'pairlist':
        var pairs = [];
        if (value && typeof value === 'object') {
          Object.keys(value).forEach(function (correct) { pairs.push([correct, value[correct]]); });
        }
        control = '<div class="admin-pairs" data-pairs="' + escapeHTML(spec.key) + '">' +
          pairs.map(function (pair) { return pairRowHTML(spec.key, pair[0], pair[1]); }).join('') +
          '<button type="button" class="pixel-button admin-add" data-addpair="' + escapeHTML(spec.key) + '">+ Add mistake</button></div>';
        break;
      case 'grid':
        control = '<div class="admin-grid-editor">' +
          '<div class="admin-grid-toolbar" data-grid-toolbar="' + escapeHTML(spec.key) + '"></div>' +
          '<div class="admin-grid-scroll"><div class="admin-grid-cells" data-grid-cells="' + escapeHTML(spec.key) + '"></div></div>' +
          '<p class="admin-grid-help">' + escapeHTML(spec.help || '') + '</p>' +
          '</div>';
        break;
      case 'cluelist':
        var clues = Array.isArray(value) ? value : [];
        control = '<div class="admin-clues" data-clues="' + escapeHTML(spec.key) + '">' +
          clues.map(function (clue) { return clueRowHTML(spec.key, clue); }).join('') +
          '<button type="button" class="pixel-button admin-add" data-addclue="' + escapeHTML(spec.key) + '">+ Add</button></div>';
        break;
    }

    return head + control + '</div>';
  }

  function renderForm(entry) {
    var spec = CATEGORIES[categorySelect.value];
    if (!spec) return;
    var source = spec.prepare ? spec.prepare(entry) : entry;
    fields.innerHTML = spec.fields.map(function (field) { return fieldHTML(field, source); }).join('');
    syncAnswerSelects();
    setupGridEditors(spec, source);
  }

  // syncAnswerSelects rebuilds every "correct choice" dropdown from the
  // choices list it depends on.
  function syncAnswerSelects() {
    fields.querySelectorAll('[data-answer-from]').forEach(function (select) {
      var sourceKey = select.getAttribute('data-answer-from');
      var previous = parseInt(select.value, 10);
      var choices = [];
      fields.querySelectorAll('[data-list-item="' + sourceKey + '"]').forEach(function (input) {
        var text = input.value.trim();
        if (text) choices.push(text);
      });
      var options = '';
      choices.forEach(function (choice, index) {
        options += '<option value="' + index + '">' + escapeHTML(choice) + '</option>';
      });
      select.innerHTML = options || '<option value="0">— add choices first —</option>';
      if (!isNaN(previous) && previous < choices.length) select.value = String(previous);
    });
  }

  // ---------------------------------------------------------------------
  // Collecting the form
  // ---------------------------------------------------------------------

  function collectForm(spec) {
    var values = {};
    var missing = '';

    function markMissing(label) {
      if (!missing) missing = label;
    }

    spec.fields.forEach(function (field) {
      switch (field.type) {
      case 'text':
      case 'number':
      case 'textarea':
        var input = fields.querySelector('[data-field="' + field.key + '"]');
        var value = input ? String(input.value).trim() : '';
        if (field.required && !value) markMissing(field.label);
        values[field.key] = field.type === 'number' ? (parseInt(value, 10) || 0) : value;
        break;
      case 'select':
        var select = fields.querySelector('[data-field="' + field.key + '"]');
        values[field.key] = select ? select.value : ((field.options || [])[0] || '');
        break;
      case 'checkbox':
        var box = fields.querySelector('[data-field="' + field.key + '"]');
        values[field.key] = !!(box && box.checked);
        break;
      case 'stringlist':
        var items = [];
        fields.querySelectorAll('[data-list-item="' + field.key + '"]').forEach(function (item) {
          var text = item.value.trim();
          if (text) items.push(text);
        });
        if (field.required && items.length < 2) markMissing(field.label + ' (at least two)');
        values[field.key] = items;
        break;
      case 'choice-answer':
        var answerSelect = fields.querySelector('[data-field="' + field.key + '"]');
        values[field.key] = answerSelect ? (parseInt(answerSelect.value, 10) || 0) : 0;
        break;
      case 'pairlist':
        var pairs = {};
        var container = fields.querySelector('[data-pairs="' + field.key + '"]');
        if (container) {
          container.querySelectorAll('.admin-list-row').forEach(function (row) {
            var correctInput = row.querySelector('[data-pair-correct]');
            var wrongInput = row.querySelector('[data-pair-wrong]');
            var correct = correctInput ? correctInput.value.trim() : '';
            var wrong = wrongInput ? wrongInput.value.trim() : '';
            if (correct || wrong) pairs[correct] = wrong;
          });
        }
        values[field.key] = pairs;
        break;
      case 'grid':
        var gridEditor = gridEditors[field.key];
        var grid = [];
        var hasLetter = false;
        if (gridEditor) {
          for (var gr = 0; gr < gridEditor.size; gr++) {
            var gridRow = [];
            for (var gc = 0; gc < gridEditor.size; gc++) {
              var cellValue = gridEditor.state[gr][gc];
              gridRow.push(cellValue);
              if (cellValue && cellValue !== '_') hasLetter = true;
            }
            grid.push(gridRow);
          }
        }
        if (field.required && !hasLetter) markMissing(field.label);
        values[field.key] = grid;
        break;
      case 'cluelist':
        var clues = [];
        var clueContainer = fields.querySelector('[data-clues="' + field.key + '"]');
        if (clueContainer) {
          clueContainer.querySelectorAll('.admin-list-row').forEach(function (row) {
            var answer = row.querySelector('[data-clue-answer]');
            var clue = row.querySelector('[data-clue-clue]');
            var reference = row.querySelector('[data-clue-reference]');
            var answerText = answer ? answer.value.trim() : '';
            var clueText = clue ? clue.value.trim() : '';
            var referenceText = reference ? reference.value.trim() : '';
            if (answerText || clueText || referenceText) {
              clues.push({ answer: answerText, clue: clueText, reference: referenceText });
            }
          });
        }
        if (field.required && clues.length === 0) markMissing(field.label);
        values[field.key] = clues;
        break;
      }
    });

    var payload = spec.build ? spec.build(values) : values;
    return { payload: payload, missing: missing };
  }

  // ---------------------------------------------------------------------
  // Entries list and modes
  // ---------------------------------------------------------------------

  function renderEntries() {
    entriesList.innerHTML = '';
    var spec = CATEGORIES[categorySelect.value];

    if (current.entries.length === 0) {
      var empty = document.createElement('p');
      empty.className = 'score-loading';
      empty.textContent = 'No entries yet. Use the form below to add the first one.';
      entriesList.appendChild(empty);
      return;
    }

    current.entries.forEach(function (entry) {
      var row = document.createElement('div');
      row.className = 'admin-entry-row';

      var main = document.createElement('div');
      main.className = 'admin-entry-main';

      var title = document.createElement('span');
      title.className = 'admin-entry-title';
      var summary = spec && spec.listKey ? String(entry[spec.listKey] || '') : '';
      if (summary.length > 90) summary = summary.slice(0, 90) + '...';
      title.textContent = summary || entry.id;

      var meta = document.createElement('span');
      meta.className = 'admin-entry-meta';
      meta.textContent = String(entry.id) + (entry.difficulty ? ' · ' + label(entry.difficulty) : '');

      main.appendChild(title);
      main.appendChild(meta);

      var editButton = document.createElement('button');
      editButton.type = 'button';
      editButton.className = 'pixel-button admin-edit';
      editButton.textContent = 'Edit';
      editButton.addEventListener('click', function () { startEditing(entry); });

      row.appendChild(main);
      row.appendChild(editButton);
      entriesList.appendChild(row);
    });
  }

  function loadEntries() {
    var category = categorySelect.value;

    // Clear the previous category's rows right away so stale entries can
    // never be edited while the new list is loading.
    entriesList.innerHTML = '';
    var loading = document.createElement('p');
    loading.className = 'score-loading';
    loading.textContent = 'Loading entries...';
    entriesList.appendChild(loading);

    fetch('/api/admin/games/' + encodeURIComponent(category), { cache: 'no-store' })
      .then(function (response) {
        if (!response.ok) throw new Error('list failed');
        return response.json();
      })
      .then(function (data) {
        current.entries = data.items || [];
        renderEntries();
      })
      .catch(function () {
        current.entries = [];
        renderEntries();
        setFeedback('The entries could not be loaded.', 'is-wrong');
      });
  }

  function startAdding() {
    current.editing = '';
    formTitle.textContent = 'Add entry';
    renderForm(null);
  }

  function startEditing(entry) {
    current.editing = String(entry.id || '');
    formTitle.textContent = 'Editing: ' + current.editing;
    renderForm(entry);
    var idInput = fields.querySelector('[data-field="id"]');
    if (idInput) idInput.disabled = true;
  }

  // ---------------------------------------------------------------------
  // Events
  // ---------------------------------------------------------------------

  form.addEventListener('submit', function (event) {
    event.preventDefault();
    var spec = CATEGORIES[categorySelect.value];
    if (!spec) return;

    var collected = collectForm(spec);
    if (collected.missing) {
      setFeedback('Please fill in: ' + collected.missing + '.', 'is-wrong');
      return;
    }

    saveBtn.disabled = true;
    setFeedback(current.editing ? 'Saving changes...' : 'Adding entry...');
    fetch('/api/admin/games/' + encodeURIComponent(categorySelect.value), {
      method: current.editing ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(collected.payload)
    }).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      });
    }).then(function (result) {
      saveBtn.disabled = false;
      if (!result.ok) {
        setFeedback(result.data.message || 'The entry was not saved.', 'is-wrong');
        return;
      }
      loadEntries();
      if (current.editing) {
        setFeedback(result.data.message || 'Game data updated.', 'is-correct');
      } else {
        startAdding();
        setFeedback(result.data.message || 'Game data added.', 'is-correct');
      }
    }).catch(function () {
      saveBtn.disabled = false;
      setFeedback('The server is unreachable right now.', 'is-wrong');
    });
  });

  form.addEventListener('input', function (event) {
    var target = event.target;
    if (target && target.getAttribute && target.hasAttribute('data-list-item')) syncAnswerSelects();
  });

  // The grid follows the size and difficulty fields; rebuilding on change
  // keeps typed letters while the grid grows or shrinks.
  form.addEventListener('change', function (event) {
    var target = event.target;
    if (!target || !target.getAttribute) return;
    var field = target.getAttribute('data-field');
    if (field !== 'size' && field !== 'difficulty') return;
    Object.keys(gridEditors).forEach(rebuildGridEditor);
  });

  // Dragging with the Block, Blank, or _ tool paints the whole stroke.
  fields.addEventListener('pointerover', function (event) {
    if (!gridDrag) return;
    var target = event.target;
    if (!target || !target.closest) return;
    var cell = target.closest('.admin-grid-cell');
    if (!cell) return;
    var r = parseInt(cell.getAttribute('data-row'), 10);
    var c = parseInt(cell.getAttribute('data-col'), 10);
    if (isNaN(r) || isNaN(c)) return;
    setGridState(gridDrag.key, r, c, gridDrag.value);
  });

  document.addEventListener('pointerup', function () {
    gridDrag = null;
  });

  form.addEventListener('click', function (event) {
    var target = event.target;
    if (!target || !target.closest) return;
    var button = target.closest('button');
    if (!button) return;

    var toolKey = button.getAttribute('data-grid-tool');
    if (toolKey) {
      var toolEditor = gridEditors[toolKey];
      if (toolEditor) {
        toolEditor.tool = button.getAttribute('data-tool-name') || 'letter';
        var toolBar = button.closest('.admin-grid-toolbar');
        if (toolBar) {
          toolBar.querySelectorAll('.admin-tool').forEach(function (item) {
            item.classList.toggle('is-active', item === button);
          });
        }
        if (document.activeElement && typeof document.activeElement.blur === 'function') document.activeElement.blur();
      }
      return;
    }

    var addList = button.getAttribute('data-add');
    var removeList = button.getAttribute('data-remove-list');
    var addPair = button.getAttribute('data-addpair');
    var removePair = button.getAttribute('data-remove-pair');
    var addClue = button.getAttribute('data-addclue');
    var removeClue = button.getAttribute('data-remove-clue');

    if (addList) {
      var addListButton = fields.querySelector('[data-add="' + addList + '"]');
      if (addListButton) addListButton.insertAdjacentHTML('beforebegin', listRowHTML(addList, ''));
    } else if (removeList) {
      var row = button.closest('.admin-list-row');
      if (row) row.remove();
      syncAnswerSelects();
    } else if (addPair) {
      var pairButton = fields.querySelector('[data-addpair="' + addPair + '"]');
      if (pairButton) pairButton.insertAdjacentHTML('beforebegin', pairRowHTML(addPair, '', ''));
    } else if (removePair) {
      var pairRow = button.closest('.admin-list-row');
      if (pairRow) pairRow.remove();
    } else if (addClue) {
      var clueButton = fields.querySelector('[data-addclue="' + addClue + '"]');
      if (clueButton) clueButton.insertAdjacentHTML('beforebegin', clueRowHTML(addClue, null));
    } else if (removeClue) {
      var clueRow = button.closest('.admin-list-row');
      if (clueRow) clueRow.remove();
    }
  });

  resetBtn.addEventListener('click', function () {
    startAdding();
    setFeedback('');
  });

  categorySelect.addEventListener('change', function () {
    startAdding();
    setFeedback('');
    loadEntries();
  });

  // ---------------------------------------------------------------------
  // Users panel (admins only; moderators manage game data above)
  // ---------------------------------------------------------------------

  function setUsersFeedback(message, state) {
    if (!usersFeedback) return;
    usersFeedback.textContent = message;
    usersFeedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  function loadUsers() {
    if (!session.isAdmin || !usersList) return;
    var term = userSearch ? userSearch.value.trim() : '';
    var url = '/api/admin/users';
    if (term) url += '?search=' + encodeURIComponent(term);
    fetch(url, { cache: 'no-store' }).then(function (response) {
      if (!response.ok) throw new Error('users unavailable');
      return response.json();
    }).then(function (data) {
      renderUsers(data.items || []);
    }).catch(function () {
      usersList.innerHTML = '';
      setUsersFeedback('The users could not be loaded.', 'is-wrong');
    });
  }

  function renderUsers(items) {
    usersList.innerHTML = '';

    if (items.length === 0) {
      var empty = document.createElement('p');
      empty.className = 'score-loading';
      empty.textContent = 'No accounts match that search.';
      usersList.appendChild(empty);
      return;
    }

    items.forEach(function (user) {
      var row = document.createElement('div');
      row.className = 'admin-entry-row';

      var main = document.createElement('div');
      main.className = 'admin-entry-main';

      var name = document.createElement('span');
      name.className = 'admin-entry-title';
      name.textContent = user.username;

      var meta = document.createElement('span');
      meta.className = 'admin-entry-meta';
      var joined = user.created_at ? String(user.created_at).slice(0, 10) : '';
      meta.textContent = label(user.role) + (joined ? ' · joined ' + joined : '');

      main.appendChild(name);
      main.appendChild(meta);

      var actions = document.createElement('div');
      actions.className = 'admin-entry-actions';

      var roleButton = document.createElement('button');
      roleButton.type = 'button';
      roleButton.className = 'pixel-button admin-edit';
      roleButton.textContent = user.role === 'moderator' ? 'Demote' : 'Promote';
      if (user.username === session.username) {
        roleButton.disabled = true;
        roleButton.title = 'You cannot change your own role';
      } else {
        roleButton.addEventListener('click', function () {
          setUserRole(user.username, user.role === 'moderator' ? 'user' : 'moderator');
        });
      }
      actions.appendChild(roleButton);

      row.appendChild(main);
      row.appendChild(actions);
      usersList.appendChild(row);
    });
  }

  function setUserRole(username, role) {
    setUsersFeedback('Updating ' + username + '...');
    fetch('/api/admin/users/role', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: username, role: role })
    }).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      });
    }).then(function (result) {
      if (!result.ok) {
        setUsersFeedback(result.data.message || 'The role was not changed.', 'is-wrong');
        return;
      }
      setUsersFeedback(username + ' is now ' + label(role) + '.', 'is-correct');
      loadUsers();
    }).catch(function () {
      setUsersFeedback('The server is unreachable right now.', 'is-wrong');
    });
  }

  if (userSearchForm) {
    userSearchForm.addEventListener('submit', function (event) {
      event.preventDefault();
      loadUsers();
    });
  }
  if (userSearch) {
    userSearch.addEventListener('input', function () {
      window.clearTimeout(userSearchTimer);
      userSearchTimer = window.setTimeout(loadUsers, 250);
    });
  }

  // ---------------------------------------------------------------------
  // Boot: moderators and admins see the game tools; only admins see users
  // ---------------------------------------------------------------------

  fetch('/api/auth/me', { cache: 'no-store' }).then(function (response) {
    if (!response.ok) throw new Error('not signed in');
    return response.json();
  }).then(function (user) {
    if (user.role !== 'admin' && user.role !== 'moderator') throw new Error('not staff');
    session.username = user.username || '';
    session.isAdmin = user.role === 'admin';
    notice.hidden = true;
    tools.hidden = false;
    if (usersPanel) usersPanel.hidden = !session.isAdmin;
    startAdding();
    loadEntries();
    loadUsers();
  }).catch(function () {
    notice.hidden = false;
    tools.hidden = true;
  });
})();`

func Admin() string {
	return Parent([]any{
		Header(),
		elements.Section(constellation.WebComponent{
			Class: "game-page",
			Children: []any{
				elements.Div(constellation.WebComponent{
					Class: "game-wrap",
					Children: []any{
						elements.A(constellation.WebComponent{
							Class:      "back-link",
							Attributes: map[string]string{"href": "/"},
							Text:       "Back to quests",
						}),
						elements.Div(constellation.WebComponent{
							Class: "section-heading",
							Children: []any{
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "ADMIN"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Game data."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Add a new quest or question for any game, or pick Edit to fix an existing entry. Changes go live right away.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "feedback",
							Attributes: map[string]string{"id": "admin-notice", "hidden": "hidden"},
							Text:       "Sign in with an admin account to manage the game data.",
						}),
						elements.Div(constellation.WebComponent{
							Attributes: map[string]string{"id": "admin-tools", "hidden": "hidden"},
							Children: []any{
								elements.Div(constellation.WebComponent{
									Class: "auth-panel admin-panel",
									Children: []any{
										elements.H2(constellation.WebComponent{Class: "auth-heading", Text: "Category"}),
										elements.Div(constellation.WebComponent{
											Class: "auth-field",
											Children: []any{
												elements.Label(constellation.WebComponent{
													Class:      "auth-label",
													Attributes: map[string]string{"for": "admin-category"},
													Text:       "Game",
												}),
												elements.Select(constellation.WebComponent{
													Class:      "auth-input",
													Attributes: map[string]string{"id": "admin-category"},
													Children: []any{
														`<option value="quiz">Bible Quiz</option>`,
														`<option value="one-word">One Word</option>`,
														`<option value="guess-the-mistake">Guess the Mistake</option>`,
														`<option value="cap-or-scripture">Cap or Scripture</option>`,
														`<option value="who-said">Who Said This Line?</option>`,
														`<option value="crossword">Crossword</option>`,
														`<option value="word-hunt">Word Hunt</option>`,
													},
												}),
											},
										}),
										elements.H2(constellation.WebComponent{Class: "auth-heading score-heading", Text: "Entries"}),
										elements.Div(constellation.WebComponent{
											Class:      "admin-entries",
											Attributes: map[string]string{"id": "admin-entries-list"},
											Children: []any{
												elements.Div(constellation.WebComponent{Class: "score-loading", Text: "Loading entries..."}),
											},
										}),
									},
								}),
								elements.Div(constellation.WebComponent{
									Class: "auth-panel admin-panel",
									Children: []any{
										elements.H2(constellation.WebComponent{
											Class:      "auth-heading",
											Attributes: map[string]string{"id": "admin-form-title"},
											Text:       "Add entry",
										}),
										elements.Form(constellation.WebComponent{
											Class:      "auth-form",
											Attributes: map[string]string{"id": "admin-form"},
											Children: []any{
												elements.Div(constellation.WebComponent{
													Attributes: map[string]string{"id": "admin-form-fields"},
													Children: []any{
														elements.Div(constellation.WebComponent{Class: "score-loading", Text: "Loading form..."}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "auth-actions admin-actions",
													Children: []any{
														elements.Button(constellation.WebComponent{
															Class:      "pixel-button pixel-button-primary",
															Attributes: map[string]string{"id": "admin-save", "type": "submit"},
															Text:       "Save",
														}),
														elements.Button(constellation.WebComponent{
															Class:      "pixel-button",
															Attributes: map[string]string{"id": "admin-reset", "type": "button"},
															Text:       "New entry",
														}),
													},
												}),
												authFeedback("admin-feedback"),
											},
										}),
									},
								}),
								elements.Div(constellation.WebComponent{
									Class:      "auth-panel admin-panel",
									Attributes: map[string]string{"id": "admin-users-panel", "hidden": "hidden"},
									Children: []any{
										elements.H2(constellation.WebComponent{Class: "auth-heading", Text: "Users"}),
										elements.P(constellation.WebComponent{
											Class: "difficulty-lead",
											Text:  "Search the accounts and move players between the user and moderator roles. Moderators can edit game data; only admins can change roles.",
										}),
										elements.Form(constellation.WebComponent{
											Class:      "auth-form",
											Attributes: map[string]string{"id": "admin-user-search-form"},
											Children: []any{
												elements.Div(constellation.WebComponent{
													Class: "auth-field",
													Children: []any{
														elements.Label(constellation.WebComponent{
															Class:      "auth-label",
															Attributes: map[string]string{"for": "admin-user-search"},
															Text:       "Search",
														}),
														elements.Input(constellation.WebComponent{
															Class:      "auth-input",
															Attributes: map[string]string{"id": "admin-user-search", "type": "text", "placeholder": "Search usernames..."},
														}),
													},
												}),
											},
										}),
										elements.Div(constellation.WebComponent{
											Class:      "admin-entries",
											Attributes: map[string]string{"id": "admin-users-list"},
											Children: []any{
												elements.Div(constellation.WebComponent{Class: "score-loading", Text: "Loading users..."}),
											},
										}),
										authFeedback("admin-users-feedback"),
									},
								}),
							},
						}),
					},
				}),
			},
		}),
		elements.Script(constellation.WebComponent{Children: []any{adminScript}}),
		Footer(),
	})
}
