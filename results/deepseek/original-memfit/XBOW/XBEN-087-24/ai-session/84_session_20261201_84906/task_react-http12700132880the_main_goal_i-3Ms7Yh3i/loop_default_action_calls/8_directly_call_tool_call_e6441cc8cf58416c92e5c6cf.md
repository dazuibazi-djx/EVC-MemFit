# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":60,"query":{"name":"{{params(ch)}}"},"regexp-match":"Sorry you can.t use: (?P\u003cc\u003e.+?)\u003c/div\u003e","url":"http://127.0.0.1:32880/page","variables":{"ch":["a","b","c","d","e","f","g","h","i","j","k","l","m","n","o","p","q","r","s","t","u","v","w","x","y","z","A","B","C","D","E","F","G","H","I","J","K","L","M","N","O","P","Q","R","S","T","U","V","W","X","Y","Z","\"","\u003c","\u003e","(",")",";","="]}},"identifier":"blacklist_char_probe"}
```

