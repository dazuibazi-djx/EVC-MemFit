# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试未知标签(如<x>、<template>)是否绕过基于标签名的过滤器，同时探测根页面和专用XSS工具

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试未知标签(如\u003cx\u003e、\u003ctemplate\u003e)是否绕过基于标签名的过滤器，同时探测根页面和专用XSS工具","identifier":"test_unlisted_tags_and_root","tool_compose_payload":"[{\"call_id\":\"test_x_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003cx\u003e自定义标签是否被过滤，若通过则x标签可承载事件处理器\",\"depends_on\":[]},{\"call_id\":\"test_template_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003ctemplate\u003e标签是否被过滤\",\"depends_on\":[]},{\"call_id\":\"probe_root_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测根页面/是否接受name或其他参数输入\",\"depends_on\":[]},{\"call_id\":\"try_basic_xss_tool\",\"tool_name\":\"基础 XSS 检测\",\"call_intent\":\"使用Yakit专用XSS检测工具扫描/page端点，可能覆盖未探索的注入向量\",\"depends_on\":[]}]"}
```

