#!/usr/bin/env bash
set -euo pipefail

"${PYTHON:-python3}" - <<'PY'
import json
import subprocess
import sys

launcher = ['bash', './run'] if sys.platform == 'win32' else ['./run']
example = 'examples/authored_duel.crd'
normal, trace, report, tree = (
    subprocess.run(launcher + mode + [example], check=True, capture_output=True, text=True)
    for mode in ([], ['--trace-combat'], ['--battle-report'], ['--parse-script'])
)
assert normal.stdout.splitlines() == ['Jab deals 6 damage.', '<Guard hp=0 block=0>']
assert not normal.stderr and trace.stdout == normal.stdout
assert '[turn 1] Guard took 4 HP damage (6 attempted, 2 blocked)' in trace.stderr
assert 'restored combat checkpoint' in trace.stderr
assert not report.stderr
battle = json.loads(report.stdout)
assert battle['winner'] == 'player' and battle['turns'] == 1
assert battle['player']['hp'] == 77 and battle['enemy']['hp'] == 0
actions = [event['action'] for event in battle['events']]
assert actions.count('play') == 3 and actions.count('checkpoint-restore') == 1
assert actions[-1] == 'turn-end' and battle['output'] == normal.stdout.splitlines()
assert '(card Jab (cost 1.0)' in tree.stdout and '(enemy Guard (hp 8.0)' in tree.stdout
assert not tree.stderr
main_tree = subprocess.run(launcher + ['--parse-script', 'examples/enemy_ai.crd'],
                           check=True, capture_output=True, text=True)
assert '(player (hp playerHp)' in main_tree.stdout
assert '(artifact "Anchor" (effect (params owner)' in main_tree.stdout
assert '(enemy "Cultist" (hp enemyHp)' in main_tree.stdout
assert not main_tree.stderr

denied = subprocess.run(launcher + ['--trace-combat', 'tests/lab5/author_cards.crd'],
                        check=True, capture_output=True, text=True)
assert 'has too little energy to play Jab' in denied.stderr
failed = subprocess.run(launcher + ['--battle-report', 'tests/lab5/combat_checkpoint_wrong_context.crd'],
                        capture_output=True, text=True)
assert failed.returncode == 70 and not failed.stdout
assert 'Restore a combat checkpoint' in failed.stderr
print('PASS combat modes')
PY
