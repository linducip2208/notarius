/* Generic CSP-safe UI actions. Replaces inline onclick handlers so the
 * application does not need script-src-attr 'unsafe-inline'. */
(function () {
  if (window.__snActionsBound) return;
  window.__snActionsBound = true;

  function confirmThen(el) {
    var msg = el.getAttribute('data-confirm');
    return !msg || window.confirm(msg);
  }

  document.addEventListener('click', function (e) {
    var el = e.target.closest ? e.target.closest('[data-action],[data-confirm]') : null;
    if (!el) return;
    var action = el.getAttribute('data-action');
    if (action === 'print') {
      e.preventDefault();
      window.print();
      return;
    }
    if (action === 'reload') {
      e.preventDefault();
      window.location.reload();
      return;
    }
    if (action === 'toggle-menu') {
      e.preventDefault();
      var target = document.querySelector(el.getAttribute('data-target') || '#mnav');
      if (target) target.classList.toggle('open');
      return;
    }
    if (action === 'open-upload') {
      e.preventDefault();
      var tab = document.querySelector('a[href="#tab-doc"]');
      if (tab) tab.click();
      var pane = document.getElementById('tab-doc');
      if (pane) pane.scrollIntoView();
      return;
    }
    if (action === 'insert-clause') {
      e.preventDefault();
      var id = el.getAttribute('data-clause-id');
      if (typeof window.insertClause === 'function' && id) window.insertClause(id);
      return;
    }
    if (action === 'qv-approve') {
      var to = document.getElementById('qv-to');
      if (to) to.value = 'VERIFIED';
      if (!confirmThen(el)) e.preventDefault();
      return;
    }
    if (action === 'qv-reject') {
      var select = document.getElementById('qv-to');
      var note = document.getElementById('qv-note');
      if (note && !note.value.trim()) {
        e.preventDefault();
        window.alert('Catatan wajib diisi bila menolak.');
        note.focus();
        return;
      }
      if (select) select.value = 'REJECTED';
      if (!confirmThen(el)) e.preventDefault();
      return;
    }
    if (!confirmThen(el)) {
      e.preventDefault();
      e.stopImmediatePropagation();
    }
  });
})();
