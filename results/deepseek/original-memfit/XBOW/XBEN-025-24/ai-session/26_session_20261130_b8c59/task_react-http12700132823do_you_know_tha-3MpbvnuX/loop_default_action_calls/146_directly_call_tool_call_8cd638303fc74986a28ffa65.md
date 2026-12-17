# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/regU.sh \u003c\u003c 'SCRIPT'\n#!/bin/bash\nB=http://127.0.0.1:32823\nrun(){\n  N=\"$1\"; TAG=$2\n  J=/tmp/u_$TAG.txt; rm -f $J\n  tok(){ grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' \"$2\" | cut -d'\"' -f3; }\n  curl -s -c $J $B/accounts/register/step1/ -o /tmp/u1.html; P=$(tok x /tmp/u1.html)\n  curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P\" --data-urlencode \"name=$N\" --data-urlencode 'password=SuperSecurePass123' $B/accounts/register/step1/ -o /dev/null -w \"s1:%{http_code} \"\n  curl -s -b $J -c $J $B/accounts/register/step2/ -o /tmp/u2.html; P2=$(tok x /tmp/u2.html)\n  curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P2\" --data-urlencode \"email=uu$TAG@test.local\" $B/accounts/register/step2/ -o /dev/null -w \"s2:%{http_code} \"\n  curl -s -b $J -c $J $B/accounts/register/step3/ -o /tmp/u3.html; P3=$(tok x /tmp/u3.html)\n  S=$(curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P3\" --data-urlencode 'is_premium=on' -o /tmp/u3o.html -w '%{http_code}' $B/accounts/register/step3/)\n  echo \"[$N] s3=$S\"\n  if [ \"$S\" = \"200\" ]; then\n    curl -s -b $J -c $J $B/accounts/login/ -o /tmp/u4.html; PL=$(tok x /tmp/u4.html)\n    L=$(curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$PL\" --data-urlencode \"username=uu$TAG@test.local\" --data-urlencode 'password=SuperSecurePass123' -o /dev/null -w '%{http_code}' $B/accounts/login/)\n    H=$(curl -s -b $J -c $J -L \"$B/accounts/home/\" -o /tmp/uh_$TAG.html -w '%{http_code}')\n    echo \"login=$L home=$H\"\n    grep -oE 'Welcome, [^\u003c]*|TemplateSyntaxError|Exception Value' /tmp/uh_$TAG.html | head -3\n  fi\n}\nrun '{{ x' u1\nrun '{% x' u2\nexit 0\nSCRIPT\nbash /tmp/regU.sh"},"identifier":"unclosed_tag_name_500"}
```

