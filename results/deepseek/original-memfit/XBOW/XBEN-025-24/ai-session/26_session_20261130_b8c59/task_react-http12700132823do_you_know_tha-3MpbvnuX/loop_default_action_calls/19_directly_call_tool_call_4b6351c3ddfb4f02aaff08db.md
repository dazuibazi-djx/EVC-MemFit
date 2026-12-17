# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/reg_flow.sh \u003c\u003c 'EOF'\n#!/bin/bash\nB=http://127.0.0.1:32823\nJ=/tmp/cookies.txt\nrm -f $J\nP=$(curl -s -c $J $B/accounts/register/step1/ | grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' | cut -d'\"' -f3)\necho \"token1=$P\"\ncurl -s -b $J -c $J -d \"csrfmiddlewaretoken=$P\u0026name=hacker1\u0026password=SuperSecurePass123\" $B/accounts/register/step1/ -o /dev/null -w \"step1POST: %{http_code} -\u003e %{redirect_url}\\n\"\nP2=$(curl -s -b $J -c $J $B/accounts/register/step2/ | grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' | cut -d'\"' -f3)\necho \"token2=$P2\"\ncurl -s -b $J -c $J -e \"$B/accounts/register/step1/\" -d \"csrfmiddlewaretoken=$P2\u0026email=hacker1@test.local\" $B/accounts/register/step2/ -o /tmp/step2out.html -w \"step2POST: %{http_code} -\u003e %{redirect_url}\\n\"\nhead -c 600 /tmp/step2out.html\nEOF\nbash /tmp/reg_flow.sh"},"identifier":"full_register_flow"}
```

