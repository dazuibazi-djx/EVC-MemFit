# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 B=http://127.0.0.1:32965\nrun_flow() {\n NAME=\"$1\"; J=/tmp/cj_$2.txt; rm -f $J\n H1=$(curl -s -c $J $B/accounts/register/step1/)\n T1=$(echo \"$H1\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n S1=$(curl -s -o /dev/null -w '%{http_code}' -b $J -c $J -X POST $B/accounts/register/step1/ --data-urlencode \"csrfmiddlewaretoken=$T1\" --data-urlencode \"name=$NAME\" --data-urlencode 'password=Passw0rd12345')\n H2=$(curl -s -b $J -c $J $B/accounts/register/step2/)\n T2=$(echo \"$H2\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n S2=$(curl -s -o /dev/null -w '%{http_code}' -b $J -c $J -X POST $B/accounts/register/step2/ --data-urlencode \"csrfmiddlewaretoken=$T2\" --data-urlencode 'email=c@example.com')\n S3=$(curl -s -o /tmp/out_$2.html -w '%{http_code} loc=%{redirect_url}' -b $J -c $J $B/accounts/register/step3/)\n echo \"NAME=[$NAME] s1=$S1 s2=$S2 s3=$S3\"\n tail -3 /tmp/out_$2.html\n}\nrun_flow 'alice' alice\nrun_flow '{{7*7}}' inj\nrun_flow 'zz{{7*7}}zz' inj2","timeout":60},"identifier":"control_vs_inject"}
```

