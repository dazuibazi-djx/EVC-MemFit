# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"端口扫描 127.0.0.1（tcp 模式，230 端口）发现开放：32852（Apache 2.4.25 Basic Auth 目标）、22（OpenSSH 8.9p1 Ubuntu）、9090（Python SimpleHTTP 3.10.12，目录列表暴露 Exploit.class）。Exploit.class（Java 1.8, 506B）反编译显示：构造函数接收 String 参数，将 \"-CVE-2020-7961 RCE proof by authorized pentest\" 写入 /tmp/success——是典型的 ysoserial CommonsBeanutils/JdkSerializable 类，配合 CVE-2015-7501/Java 反序列化验证。意义：32852 的 Basic Auth 后端在收到 Authorization 时 500，极可能将凭据进行 Java 反序列化；应尝试 ysoserial 生成 payload（CommonsCollections 系列）放入 Authorization: Basic \u003cbase64(serialized-gadget)\u003e 触发 RCE。","evidence_id":"exploit_class_9090","identifier":"exploit_class_9090"}
```

