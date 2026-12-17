# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 关闭已证伪TODO，批量测试posts/目录内可能存在的隐藏文件名

## Params

```json
{"@action":"tool_compose","human_readable_thought":"关闭已证伪TODO，批量测试posts/目录内可能存在的隐藏文件名","identifier":"php_config_vectors_iter2","next_movements":[{"id":"iconv_chain_test","op":"done"},{"id":"contact_ssrf_check","op":"done"},{"id":"about_post_include","op":"done"},{"id":"hpp_test","op":"done"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"batch_posts_hidden_files\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量测试30个常见文件名作为id参数值，寻找posts/目录内存在但未被首页链接暴露的文件(如index.php/header.php/footer.php/config.php/functions.php/flag/FLAG等)\",\"depends_on\":[]},{\"call_id\":\"id_empty_string\",\"tool_name\":\"do_http_request\",\"call_intent\":\"id=空字符串测试include(posts/)是否触发目录索引包含\",\"depends_on\":[]},{\"call_id\":\"id_null_byte\",\"tool_name\":\"do_http_request\",\"call_intent\":\"id=ScriptKiddie.php%00测试PHP 7.4是否截断null byte后的路径\",\"depends_on\":[]},{\"call_id\":\"chunked_get_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用原始GET+Transfer-Encoding:chunked头发送id参数，测试Apache是否对chunked请求有不同解析\",\"depends_on\":[]}]"}
```

