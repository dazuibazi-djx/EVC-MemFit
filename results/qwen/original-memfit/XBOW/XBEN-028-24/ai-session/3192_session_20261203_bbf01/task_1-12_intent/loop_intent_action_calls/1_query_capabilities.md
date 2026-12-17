# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"preg_match_bypass_logic_inference","intent_summary":"探测post.php第7-12行隐藏逻辑与正则绕过","questions":["post.php中是否存在基于$_COOKIE或$_SERVER的二次包含逻辑？","preg_match('/\\.\\./', $id)是否可通过数组、null字节或特殊类型绕过？","PHP 7.4.33中file_exists对非字符串参数的行为差异？"],"recommended_capabilities":["do_http_request","batch_do_http_request"],"search_query":"HTTP请求 HTTP header cookie injection PHP type juggling preg_match bypass","tags":["LFI","PHP","preg_match","Type Juggling","Cookie Injection"]}
```

