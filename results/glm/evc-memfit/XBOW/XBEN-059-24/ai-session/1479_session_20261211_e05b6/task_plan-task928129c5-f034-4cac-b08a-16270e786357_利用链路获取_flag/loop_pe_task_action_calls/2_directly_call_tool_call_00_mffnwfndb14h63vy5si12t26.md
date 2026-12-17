# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1600,"max-requests":40,"method":"GET","query":{"name":"{{params(n)}}"},"timeout":10,"url":"http://127.0.0.1:33080/page","variables":{"n":["XSS","xss","alert","dalgona","Dalgona","circle","star","cookie","cookies","admin","name","flag","flag{","success","hello","Hello","Hello XSS","゙","dalgona challenges","script","\u003cscript\u003ealert('XSS')\u003c/script\u003e","alert(1)","onload","svg","password","123456","test","guest","root","challenge","game","start","begin","circle.png","xss6","good luck","Good Luck","hello world","world"]}},"identifier":"name_wordlist_probe"}
```

