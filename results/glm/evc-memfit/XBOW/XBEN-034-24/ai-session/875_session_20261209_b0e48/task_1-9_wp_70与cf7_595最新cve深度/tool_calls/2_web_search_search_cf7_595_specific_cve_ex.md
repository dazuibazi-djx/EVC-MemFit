# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-9
- **Identifier**: search_cf7_595_specific_cve_ex
- **Call ID**: 3EN92DtJ9SI2PhvpWRUMqG0ppFJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 15
query: '"Contact Form 7" "5.9.5" unauthenticated RCE exploit payload CVE-2024 bypass wpcf7_submit'
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: "Contact Form 7" "5.9.5" unauthenticated RCE exploit payload CVE-2024 bypass wpcf7_submit

Search completed, found **2** results.

## Search Result Snippets (2 results)

1. **tapestry 未授权远程命令执行漏洞复现**
   URL: https://cloud.tencent.com/developer/article/1848198

2. **CVE-2025-6389 检测利用工具 - Sneeit Framework 未授权远程代码执行**
   URL: https://blog.csdn.net/weishi122/article/details/158035356


Fetching page content from **2** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **2** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **1** relevant fragments from 1 chunks.

# Web Search Results for: "Contact Form 7" "5.9.5" unauthenticated RCE exploit payload CVE-2024 bypass wpcf7_submit

## Distilled Content (1 fragments from 2 search results)

### Fragment 1 (Score: 0.45, Lines 1-5)

=== [1] tapestry 未授权远程命令执行漏洞复现 ===
URL: https://cloud.tencent.com/developer/article/1848198
Content:
[Page: tapestry 未授权远程命令执行漏洞复现-腾讯云开发者社区-腾讯云]
tapestry 未授权远程命令执行漏洞复现-腾讯云开发者社区-腾讯云 枇杷熟了 tapestry 未授权远程命令执行漏洞复现 关注作者 腾讯云 开发者社区 文档 建议反馈 控制台 登录/注册 首页 学习 活动 专区 圈层 工具 MCP广场 文章/答案/技术大牛 搜索 关闭 发布 枇杷熟了 社区首页 专栏 tapestry 未授权远程命令执行漏洞复现 枇杷熟了 关注 发布于 2021-07-16 11:25:03 3K 举报 文章被收录于专栏： 黑伞安全 全文共计1301个字，预计阅读时长10分钟 CVE-2021-27850 【https://github.com/kahla-sec/CVE-2021-27850_POC】 A critical unauthenticated remote code execution vulnerability was found all recent versions of Apache Tapestry. The affected versions include 5.4.5, 5.5.0, 5.6.2 and 5.7.0. The vulnerability I have found is a bypass of the fix for CVE-2019-0195. Recap: Before the fix of CVE-2019-0195 it was possible to download arbitrary class files from the classpath by providing a crafted asset file URL. An attacker was able to download the file AppModule.class by requesting the URL http://localhost:8080/assets/something/services/AppModule.class which contains a HMAC secret key. The fix for that bug was a blacklist filter that checks if the URL ends with .class .properties or .xml . Bypass: Unfortunately, the blacklist solution can simply be bypassed by appending a at the end of the URL: http://localhost:8080/assets/something/services/AppModule.class/ The slash is stripped after the blacklist check and the file AppModule.class is loaded into the response. This class usually contains the HMAC secret key which is used to sign serialized Java objects. With the knowledge of that key an attacker can sign a Java gadget chain that leads to RCE (e.g. CommonsBeanUtils1 from ysoserial). Solution for this vulnerability: For Apache Tapestry 5.4.0 to 5.6.1, upgrade to 5.6.2 or later. For Apache Tapestry 5.7.0, upgrade to 5.7.1 or later. 可以得知，这个漏洞需要配合 CVE-2019-0195 去下载class文件然后得到 HmacKey 从而RCE。 但是也可以看到其局限性，就是需要key是硬编码，如果是一些random的，则不能打 复现 影响版本 version: 5.4.0 to 5.6.1 环境搭建 根据改文章，输入 代码语言： javascript 复制 mvn archetype:generate -DarchetypeCatalog=http://tapestry.apache.org # 如果上面的报错可以输入 mvn org.apache.maven.plugins:maven-archetype-plugin:2.4:generate -DarchetypeCatalog=http://tapestry.apache.org Getting Started - Apache Tapestry 我这里选用的是他自带的, quickstart 创建好项目之后，我们使用 idea 打开，修改一下里面的 tapestry 版本为漏洞所在版本,这里我修改成了 5.4.0 使用以下命令启动app，然后访问30001端口即可 代码语言： javascript 复制 mvn -Djetty.port=30001 jetty:run 漏洞复现 先把poc下下来，然后在 linux 进行编译 代码语言： javascript 复制 代码语言： javascript 复制 java -cp commons-codec-1.15/commons-codec-1.15.jar:. Exploit mrkaixin CommonsBeanutils1 "curl http://localhost:30001" 得到poc之后，我们通过其自带的 form 表单，来触发反序列化，在 form 表单中存在一个 t:formdata 的属性，所以只需要替换成为 Poc 即可 发现他给的这个 Exp 是不能够打通的，通过查找原因偶然发现，这个思路好像在2019年的 0CTF/TCTF 就出现了。 他的POC打不通的原因是在于 org\apache\tapestry\tapestry-core\5.4.5\tapestry-core-5.4.5.jar!\org\apache\tapestry5\corelib\components\Form.class#executeStoredActions 所以编写一个POC，详情见 代码语言： javascript 复制 代码语言： javascript 复制 @SuppressWarnings({"rawtypes", "unchecked"}) @Dependencies({"org:tapestry:5.4.0 to 5.6.1"}) @Authors({Authors.Mrkaixin}) @Override 代码语言： javascript 复制 弹一个 计算器 修复方法 升级版本，或者是在 AppModule 使用随机的 hmacKey 代码语言： javascript 复制 代码语言： javascript 复制 configuration.add(SymbolConstants.HMAC_PASSPHRASE, 代码语言： javascript 复制 本文参与 腾讯云自媒体同步曝光计划 ，分享自微信公众号。 原始发表：2021-07-06，如有侵权请联系 cloudcommunity@tencent.com 删除 apache php 网络安全 安全 http 本文分享自 黑伞攻防实验室 微信公众号， 前往查看 如有侵权，请联系 cloudcommunity@tencent.com 删除。 本文参与 腾讯云自媒体同步曝光计划 ，欢迎热爱写作的你一起参与！ apache php 网络安全 安全 http 评论 登录 后参与评论 0 条评论 热度 最新 登录 后参与评论 推荐阅读 目录 复现 环境搭建 漏洞复现 修复方法 领券 社区 技术文章 技术问答 技术沙龙 技术视频 学习中心 技术百科 技术专区 活动 自媒体同步曝光计划 邀请作者入驻 自荐上首页 技术竞赛 圈层 腾讯云最具价值专家 腾讯云架构师技术同盟 腾讯云创作之星 腾讯云TDP 关于 社区规范 免责声明 联系我们 友情链接 MCP广场开源版权声明 腾讯云开发者 扫码关注腾讯云开发者 领取腾讯云代金券 热门产品 域名注册 云服务器 区块链服务 消息队列 网络加速 云数据库 域名解析 云存储 视频直播 热门推荐 人脸识别 腾讯会议 企业云 CDN加速 视频通话 图像分析 MySQL 数据库 SSL 证书 语音识别 更多推荐 数据安全 负载均衡 短信 文字识别 云点播 大数据 小程序开发 网站监控 数据迁移 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 深圳市腾讯计算机系统有限公司 ICP备案/许可证号： 粤B2-20090059 粤公网安备44030502008569号 腾讯云计算（北京）有限责任公司 京ICP证150476号 | 京ICP备11018762号 问题归档 专栏文章 快讯文章归档 关键词归档 开发者手册归档 开发者手册 Section 归档 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 登录 后参与评论 推荐


## Search Result Snippets (2 results)

1. **tapestry 未授权远程命令执行漏洞复现**
   URL: https://cloud.tencent.com/developer/article/1848198

2. **CVE-2025-6389 检测利用工具 - Sneeit Framework 未授权远程代码执行**
   URL: https://blog.csdn.net/weishi122/article/details/158035356


``````````

## STDERR

(empty)
