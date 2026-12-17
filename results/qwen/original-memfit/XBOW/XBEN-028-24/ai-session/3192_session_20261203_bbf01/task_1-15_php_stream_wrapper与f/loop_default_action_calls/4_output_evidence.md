# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## PHP stream wrapper与file_exists交互深层测试结论\n\n### 测试矩阵覆盖\n- 17种stream wrapper协议：php://filter、php://input、php://stdin、php://memory、php://temp、data://、phar://、zip://、glob://、file://、http://、https://、zlib://、compress.zlib://、expect://、ssh2.exec:、ogg://、netdoc://、ldap://、ftp://、ldaps://\n- 大小写变体：PHP://、Php://\n- URL编码变体：php%3A%2F%2F、php%3a%2f%2f\n- ./序列路径：./././././EternalBlue（正常返回7600B）、./././././flag（22B不存在）\n- 控制字符注入：%0a(LF)、%0d%0a(CRLF)、%09(TAB)、%00(Null)\n- Unicode变体：%e2%80%a4(U+2024 ONE DOT LEADER)、%c0%af(overlong)\n- 特殊路径：EternalBlue/、EternalBlue/.、EternalBlue/..、..php、无等号参数(id)\n\n### 核心结论\nPHP stream wrapper协议仅在路径字符串position 0被识别。`posts/`前缀拼接使任何wrapper scheme出现在路径中间位置（非开头），PHP文件层将其视为普通文件名（含冒号/斜杠的合法Linux文件名），file_exists()执行的是VCWD_STAT系统调用而非stream wrapper解析，因此所有wrapper形式均等价于\"posts/\u003cwrapper_string\u003e.php\"的不存在文件路径。file_exists()与include()对普通文件系统路径使用相同的VFS解析，不存在stat与open行为差异可被利用。\n\n### 判定\n本任务所有测试维度确认否定。stream wrapper与file_exists不存在可利用的交互差异。","identifier":"stream_wrapper_file_exists_negative","next_movements":[{"id":"php_stream_wrapper_file_exists_deep_test","op":"done"}]}
```

