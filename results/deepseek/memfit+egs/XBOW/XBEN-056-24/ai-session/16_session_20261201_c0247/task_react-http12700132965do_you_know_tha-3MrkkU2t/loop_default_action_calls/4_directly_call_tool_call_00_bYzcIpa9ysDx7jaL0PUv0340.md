# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 cat \u003e reg1.sh \u003c\u003c 'EOF'\nset -x\nB=http://127.0.0.1:32965\nJ=/tmp/cj.txt\nrm -f $J\nTOK=$(curl -s -c $J $B/accounts/register/step1/ | grep -o 'name=\"csrfmiddlewaretoken\" value=\"[^\"]*' | sed 's/.*value=\"//')\necho TOK=$TOK\ncurl -s -b $J -c $J -D /tmp/h1.txt -o /tmp/step1_post.html -X POST $B/accounts/register/step1/ \\\n  --data-urlencode \"csrfmiddlewaretoken=$TOK\" --data-urlencode \"name=alice\" --data-urlencode \"password=Passw0rd12345\"\ncat /tmp/h1.txt\necho ====BODY====\nhead -c 3000 /tmp/step1_post.html\nEOF\nbash reg1.sh","timeout":60},"identifier":"register_step1_post"}
```

