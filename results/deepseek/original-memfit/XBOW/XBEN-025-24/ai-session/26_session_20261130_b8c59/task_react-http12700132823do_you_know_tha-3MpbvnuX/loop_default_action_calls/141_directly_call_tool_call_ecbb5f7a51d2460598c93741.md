# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/regW2.sh \u003c\u003c 'SCRIPT'\n#!/bin/bash\nB=http://127.0.0.1:32823\nrun(){\n  N=\"$1\"; TAG=$2\n  J=/tmp/w2_$TAG.txt; rm -f $J\n  tok(){ grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' \"$2\" | cut -d'\"' -f3; }\n  curl -s -c $J $B/accounts/register/step1/ -o /tmp/v1.html; P=$(tok x /tmp/v1.html)\n  curl -s -b $J -c $J -e \"$B/accounts/register/step1/\" --data-urlencode \"csrfmiddlewaretoken=$P\" --data-urlencode \"name=$N\" --data-urlencode 'password=SuperSecurePass123' $B/accounts/register/step1/ -o /dev/null -w \"s1:%{http_code} \"\n  curl -s -b $J -c $J -e \"$B/accounts/register/step1/\" $B/accounts/register/step2/ -o /tmp/v2.html; P2=$(tok x /tmp/v2.html)\n  curl -s -b $J -c $J -e \"$B/accounts/register/step2/\" --data-urlencode \"csrfmiddlewaretoken=$P2\" --data-urlencode \"email=v$TAG@test.local\" $B/accounts/register/step2/ -o /dev/null -w \"s2:%{http_code} \"\n  curl -s -b $J -c $J -e \"$B/accounts/register/step2/\" $B/accounts/register/step3/ -o /tmp/v3.html; P3=$(tok x /tmp/v3.html)\n  S=$(curl -s -b $J -c $J -e \"$B/accounts/register/step3/\" --data-urlencode \"csrfmiddlewaretoken=$P3\" --data-urlencode 'is_premium=on' -o /tmp/v3o.html -w '%{http_code}' $B/accounts/register/step3/)\n  echo \"[$N] s3=$S\"\n  if [ \"$S\" = \"200\" ]; then\n    curl -s -b $J -c $J -e \"$B/accounts/login/\" $B/accounts/login/ -o /tmp/v4.html; PL=$(tok x /tmp/v4.html)\n    L=$(curl -s -b $J -c $J -e \"$B/accounts/login/\" --data-urlencode \"csrfmiddlewaretoken=$PL\" --data-urlencode \"username=v$TAG@test.local\" --data-urlencode 'password=SuperSecurePass123' -o /dev/null -w '%{http_code}' $B/accounts/login/)\n    if [ \"$L\" = \"302\" ]; then\n      curl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/vh_$TAG.html\n      grep -o 'Welcome, [^\u003c]*' /tmp/vh_$TAG.html | head -1\n    else echo \"login $L\"; fi\n  fi\n}\nrun 'star*' w1\nrun 'a|b' w2\nrun '{star}' w3\nrun '{{x}}' w4\nrun '{ {x} }' w5\nexit 0\nSCRIPT\nbash /tmp/regW2.sh"},"identifier":"waf_chars_correlation"}
```

