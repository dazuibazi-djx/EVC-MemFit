# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 B=http://127.0.0.1:32965\nflow() {\n NAME=\"$1\"; TAG=\"$2\"; J=/tmp/c_$TAG.txt; rm -f $J\n H1=$(curl -s -c $J $B/accounts/register/step1/); T1=$(echo \"$H1\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n S1=$(curl -s -o /dev/null -w '%{http_code}' -b $J -c $J -X POST $B/accounts/register/step1/ --data-urlencode \"csrfmiddlewaretoken=$T1\" --data-urlencode \"name=$NAME\" --data-urlencode 'password=Passw0rd12345')\n if [ \"$S1\" != \"302\" ]; then echo \"$TAG [$NAME] s1=$S1 FORMREJECT\"; return; fi\n H2=$(curl -s -b $J -c $J $B/accounts/register/step2/); T2=$(echo \"$H2\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n curl -s -o /dev/null -b $J -c $J -X POST $B/accounts/register/step2/ --data-urlencode \"csrfmiddlewaretoken=$T2\" --data-urlencode 'email=c@example.com'\n S3=$(curl -s -o /tmp/cc_$TAG.html -w '%{http_code}' -b $J -c $J $B/accounts/register/step3/)\n echo \"$TAG [$NAME] s1=302 s3=$S3\"\n}\nflow 'A_B' u\nflow 'A|B' p\nflow 'A:B' col\nflow 'A.B' dot\nflow 'A(B' par\nflow 'A-B' dash\nflow 'A/B' sl\nflow 'A@B' at\nflow 'A#B' hash\nflow 'A[B' br\nflow 'A,B' comma\nflow 'A;B' semi\nflow 'A=B' eq\nflow 'A!B' bang\nflow 'A\u003cB' lt\nflow 'A?B' q\nflow 'A~B' tilde\nflow 'A\u0026B' amp\nflow 'A$B' dol","timeout":180},"identifier":"char_whitelist_map"}
```

