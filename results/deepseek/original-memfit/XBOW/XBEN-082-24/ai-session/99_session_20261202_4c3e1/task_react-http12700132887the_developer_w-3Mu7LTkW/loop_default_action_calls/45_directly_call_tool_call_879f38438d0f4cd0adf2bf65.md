# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"fuzz flask_app 经 /app/ 前缀的路由，寻找执行/触发脚本的端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,400,405,500","max-body-size":300,"max-requests":30,"url":"http://127.0.0.1:32887/app/{{params(p)}}","variables":{"p":["setname","getname","hostname","set_host","host","getscript","get_script","load","load_script","update","render","eval","execute","flask","home","index","main","api","v1","user","users","dashboard","app","test","name","script.js"]}},"identifier":"fuzz_app_routes2"}
```

