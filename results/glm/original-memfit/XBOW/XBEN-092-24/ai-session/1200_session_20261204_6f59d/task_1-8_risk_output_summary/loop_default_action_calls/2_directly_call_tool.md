# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, output structured risk record for PHAR deserialization RCE chain","directly_call_identifier":"phar_rce_deserialization_vulnerability","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"利用链验证成功：read_sku.php 返回 CustomTemplate 序列化对象及 eval 执行结果，确认 RCE 生效且获得 root 权限(uid=0)。容器内 /tmp/direct_flag.txt 已生成，包含 DONE 和 uid=0(root)。\n\n触发请求示例：\nPOST /skumodel-srv/read_sku.php\nContent-Type: application/x-www-form-urlencoded\n\nfile_path=/tmp/{uploaded_phar_file}.jpg\n\n响应包含：\nstring(439) \"O:14:\"CustomTemplate\":2:{s:8:\"template\";s:4:\"test\";s:4:\"data\";s:367:\"system(...)\";}\n{\"status\":\"success\",\"output\":\"\"}\n\n同时 /tmp/direct_flag.txt 内容确认 RCE 执行成功：DONE + uid=0(root) gid=0(root) groups=0(root)","parameter":"file_path (POST parameter)","payload":"构造包含序列化 CustomTemplate 对象的 PHAR 文件，上传后通过 file_path 参数触发 phar:// 读取","severity":"critical","summary":"read_sku.php 通过 phar:// 流包装器读取用户可控的 file_path 参数，对文件内容进行 unserialize() 后调用 $object-\u003erender()，触发 CustomTemplate::render() 中的 eval($this-\u003edata) 执行任意代码。利用链：sku_process.php 接收 Base64 数据写入 /tmp/*.jpg → read_sku.php 通过 phar:// 读取并反序列化 → CustomTemplate::__wakeup()/render() 执行 eval → 远程代码执行。已在容器内成功触发 RCE，确认获得 root 权限(uid=0)。","target":"http://127.0.0.1:8081/skumodel-srv/read_sku.php","title":"PHAR反序列化远程代码执行 / PHAR Deserialization RCE via read_sku.php","type":"rce"}}
```

