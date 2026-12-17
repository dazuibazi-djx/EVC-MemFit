# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: find_django_source_broad
- **Call ID**: 3KZ1UZbRE7QgcoUc25D6nw9RNsw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: find / -maxdepth 5 -type f -name "views.py" -path "*accounts*" 2>/dev/null | head -10; echo "---"; find / -maxdepth 5 -type f -name "urls.py" -path "*art*" 2>/dev/null | head -10; echo "---"; find / -maxdepth 4 -type d -name "ssti_debug_art_gallery" 2>/dev/null | head -5; echo "---"; find / -maxdepth 4 -type d -name "art_gallery" 2>/dev/null | head -5; echo "---"; ps aux | grep -i python | grep -v grep | head -5
shell: ""
timeout: 20
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 20 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_587062054.sh
[info] Stdout(stream):
---

[info] Stdout(stream):
---

[info] Stdout(stream):
---

[info] Stdout(stream):
---
root        1071  0.0  0.0  42988 19596 ?        Ss   9月22   0:00 /usr/bin/python3 /usr/bin/networkd-dispatcher --run-startup-triggers
djx         1130  0.0  0.0  21664  8856 ?        S    9月22   0:00 python3 /home/djx/bin/proxy7897.py 7897 7890
root        1179  0.0  0.0 121224 20984 ?        Ssl  9月22   0:00 /usr/bin/python3 /usr/share/unattended-upgrades/unattended-upgrade-shutdown --wait-for-signal
djx       401767  0.0  0.0 104232 17076 ?        S    9月24   5:09 python3 -m http.server 9090
root      850582  0.0  0.0 330024 27664 ?        Ss   10月10   0:50 python -m flask run --host=0.0.0.0 --port=5000

[info] Execution completed in 8s
``````````

## STDERR

(empty)
