// RunLocal-Weiterleitung: https://<host>/<funktion>?<parameter>
// leitet auf runlocal:<funktion>?<parameter> weiter.
//
// Die Seite prüft nur die Form des Funktionsnamens. Was erlaubt ist,
// entscheidet der Handler auf dem Rechner anhand seiner Konfiguration.
(function (root) {
  'use strict';

  var NAME = /^[a-z0-9][a-z0-9_-]{0,63}$/;
  var MAX_LENGTH = 4096;

  function buildTarget(pathname, search) {
    var name = String(pathname || '').replace(/^\/+|\/+$/g, '');
    try {
      name = decodeURIComponent(name);
    } catch (e) {
      return null;
    }
    name = name.toLowerCase();
    if (!NAME.test(name)) {
      return null;
    }
    var target = 'runlocal:' + name + (search || '');
    return target.length > MAX_LENGTH ? null : target;
  }

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = { buildTarget: buildTarget };
    return;
  }

  var doc = root.document;
  var target = buildTarget(root.location.pathname, root.location.search);
  var status = doc.getElementById('status');
  var retry = doc.getElementById('retry');
  var hint = doc.getElementById('hint');

  if (root.location.pathname === '/' || root.location.pathname === '') {
    status.textContent = 'RunLocal-Weiterleitung ist bereit.';
    hint.textContent = 'Aufruf: /<funktion>?<parameter>=<wert>';
    return;
  }
  if (!target) {
    status.textContent = 'Ungültiger Link.';
    hint.textContent = 'Der Funktionsname darf nur a-z, 0-9, "-" und "_" enthalten.';
    return;
  }

  retry.href = target;
  retry.hidden = false;
  status.textContent = 'Die Anwendung wird geöffnet …';
  hint.textContent = 'Bitte die Rückfrage des Browsers bestätigen. Danach kann dieser Tab geschlossen werden.';
  root.location.href = target;
})(this);
