#!/usr/bin/env bash
# The harness only runs files, so pipe into the REPL. If executeBlock didn't
# restore the environment, `print b;` would find the dead block's b and print 2.
stderr=$(mktemp) || exit 1
trap 'rm -f "$stderr"' EXIT

out=$(printf 'var a = 1;\n{ var b = 2; print b / 0; }\nprint b;\nprint a;\n' | ./run 2>"$stderr" | sed 's/> //g')
[[ "$out" == "1" ]] && grep -Fq "Undefined variable 'b'." "$stderr" && echo "PASS repl_block_error" || { echo "FAIL repl_block_error: got '$out'"; exit 1; }

# A runtime error in a function must restore the REPL's scope too.
out=$(printf 'func broken() { var callLocal = 2; print callLocal / 0; }\nbroken()\nprint callLocal;\n40 + 2\n' | ./run 2>"$stderr" | sed 's/> //g')
if [[ "$out" == "42" ]] && grep -Fq "Division by zero." "$stderr" && grep -Fq "Undefined variable 'callLocal'." "$stderr"; then
    echo "PASS repl_call_error"
else
    echo "FAIL repl_call_error: got '$out'"
    cat "$stderr"
    exit 1
fi
