# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Call ID**: 3Mrru5LuLRLaQ0VfkJ4d3QVLdIk
- **Identifier**: websearch_mitm_haproxy_hrs

## Parameters

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 30
query: mitmproxy 6.0.2 HTTP request smuggling haproxy "no option http-use-htx" Transfer-Encoding Content-Length
runtime_id: 3632d0bf-4d2e-4aad-9797-17e90ce1549e
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
## Web Search: mitmproxy 6.0.2 HTTP request smuggling haproxy "no option http-use-htx" Transfer-Encoding Content-Length

Search completed, found **13** results.

[ai-output] 2026-12-01 18:09:10: ## Web Search: mitmproxy 6.0.2 HTTP request smuggling haproxy "no option http-use-htx" Transfer-Encoding Content-Length

Search completed, found **13** results.

## Search Result Snippets (13 results)

1. **HAProxy HTTP request smuggling · GitHub**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.

This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided together:

Request to HAProxy:

2. **HAProxy HTTP request smuggling (CVE-2019-18277) - Nathan Davison**
   URL: https://nathandavison.com/blog/haproxy-http-request-smuggling
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding header remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] The HAProxy bug which allows the malformed Transfer-Encoding header through was fixed in 2.0.6 for those on 2.0.x who need the `no option http-use-htx` config. In 1.9, you should be able to use `option http-use-htx` to switch to the new HTTP decoder which is enabled by default in 2.0, which is not vulnerable to this bug. For those on 1.9 who need to use the legacy decoder or on earlier versions, the commit message  suggests it will be back ported to all maintained versions (which appears to be

3. **MitmProxy Fixes HTTP Request Smuggling attack – TheCyberThrone**
   URL: https://thecyberthrone.in/2022/03/26/mitmproxy-fixes-http-request-smuggling-attack
   Snippet: The bug only works against HTTP/1 services behind mitmproxy, which currently accounts for a very small number of web servers. HTTP/2, the more commonly used protocol, does not rely on the use of Content-Length and Transfer-Encoding headers to determine where a request body ends. [...] Instead, a built-in length field is included in each data frame, and when proxies communicate with backends using HTTP/2, there is little ambiguity on the length of each message. Therefore, this particular request smuggling bug would be ineffective against HTTP/2 services. [...] HTTP/1 services that follow the RFC7230 specification and reject headers with whitespace would also be immune against the request smuggling bug found in mitmproxy. The security bug would also be useless to attackers if the target web application is not vulnerable in some other way.

Advertisements

Services that support HTTP/2 are not configured to use it between the frontend proxy and the backend servers simply because most clients would not notice the difference.

4. **Received both a Transfer-Encoding and a Content-Length header, refusing as recommended in RFC 7230 Section 3.3.3. · Issue #4799 · mitmproxy/mitmproxy · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/issues/4799
   Snippet: > If a message is received with both a Transfer-Encoding and a  
>  Content-Length header field, the Transfer-Encoding overrides the  
>  Content-Length. Such a message might indicate an attempt to  
>  perform request smuggling (Section 9.5) or response splitting  
>  (Section 9.4) and ought to be handled as an error. A sender MUST  
>  remove the received Content-Length field prior to forwarding such  
>  a message downstream. [...] More actions

   Thanks for sharing your workaround! If we find that there are more examples of this in practice, we should add a mitmproxy option that disables this check.

   mitmproxy/mitmproxy/proxy/layers/http/\_http1.py

   Lines 236 to 237 in df32d61

   |  |
   
   | self.request = http1.read\_request\_head(request\_head) |
   | expected\_body\_size = http1.expected\_http\_body\_size(self.request) |

   is where things start to go haywire.
10. ### mhilscommentedon Mar 19, 2022 [...] Issue body actions

Starting with the release of mitmproxy 7.0.3, mitmproxy does not accept requests or responses anymore that include both a `Content-Length` and a `Transfer-Encoding` header. This follows the recommendation in RFC 7230 (emphasis mine):

5. **https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md**
   URL: https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md
   Snippet: The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.
## The HAProxy bug - sending both Transfer-Encoding and Content-Length

6. **HAProxy HTTP request smuggling**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b?permalink_comment_id=6032678
   Snippet: The HAProxy bug - sending both Transfer-Encoding and Content-Length. This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided

7. **Preventing HTTP Request Smuggling: Configuration for NGINX, HAProxy, and Envoy**
   URL: https://www.systemshardening.com/articles/network/request-smuggling-prevention
   Snippet: `# /etc/haproxy/haproxy.cfg global # Enable strict HTTP parsing. This rejects requests with: # - Both Content-Length and Transfer-Encoding # - Malformed chunked encoding # - Duplicate Content-Length with different values # - Spaces in header names tune.h2.max-concurrent-streams 100 defaults mode http option http-keep-alive # Normalize HTTP messages. HAProxy rewrites ambiguous requests # into unambiguous form before forwarding to backends. option httpclose # Close connection on invalid HTTP [...] - CL/TE (Content-Length vs Transfer-Encoding): The front-end uses `Content-Length` to determine the request boundary. The back-end uses `Transfer-Encoding: chunked`. The attacker embeds a second request inside the body that only the back-end sees.
- TE/CL: The inverse. The front-end uses `Transfer-Encoding`, the back-end uses `Content-Length`. [...] `# Place in the http {} block # Detect requests that send both Content-Length and Transfer-Encoding. # RFC 7230 Section 3.3.3: a server MUST treat such messages as malformed. map $http_transfer_encoding $smuggling_block { default 0; "~chunked.,.chunked" 1; # Duplicate chunked values "~,.chunked" 1; # Multiple TE values with chunked } # In the server {} block: server { listen 443 ssl; server_name example.com; if ($smuggling_block) { return 400; } # Reject requests with whitespace-obfuscated

8. **security: reject whitespace in HTTP/1 header names · mitmproxy/mitmproxy@b06fb6d · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/commit/b06fb6d157087d526bd02e7aadbe37c56865c71b
   Snippet: | `58` | `+ raise ValueError(f"Received an invalid header name: {name!r}. Invalid header names may introduce "` |
| `59` | `+ f"request smuggling vulnerabilities. Disable the validate_inbound_headers option "` |
| `60` | `+ f"to skip this security check.")` |
| `61` | `+` |
| `62` | `+ name_lower = name.lower()` |
| `63` | `+ te_found = te_found or name_lower == b"transfer-encoding"` |
| `64` | `+ cl_found = cl_found or name_lower == b"content-length"` |
| `65` | `+` | [...] | `105` | `+ Disabling this option makes mitmproxy vulnerable to HTTP smuggling attacks.` |
| `106` | `+ """,` |
| `107` | `+ )` |
| `101` | `108` |
| `102` | `109` | `async def running(self):` |
| `103` | `110` | `self.master = ctx.master` | [...] | `43` | `75` | `response: Optional[Response] = None` |
| `@@ -101,10 +133,8 @@ def expected_http_body_size(` |
| `101` | `133` | `# a message downstream.` |
| `102` | `134` | `#` |
| `103` | `135` | `if "transfer-encoding" in headers:` |
| `104` | `- if "content-length" in headers:` |
| `105` | `- raise ValueError("Received both a Transfer-Encoding and a Content-Length header, "` |
| `106` | `- "refusing as recommended in RFC 7230 Section 3.3.3. "` |
| `107` | `- "See  for details.")` |

9. **CL.TE Portswigger's lab. · mitmproxy/mitmproxy · Discussion #7462 · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/discussions/7462
   Snippet: |  |

| I think there should be an option for `Transfer-Encoding: chunked` either for the user to add CRLF0 manually or automatically.  This will make much easier executing HTTP request smuggling attacks when using `mtimproxy` when pentesting. |

All reactions

Sign up for free to join this conversation on GitHub. Already have an account? [Sign in to comment](/login?return_ [...] You must be logged in to vote

All reactions

0 replies

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

### mhils Jan 9, 2025 Maintainer

|  |

| mitmproxy blocks request smuggling attacks by default. If you want to forward things as-is, you need to use . |

You must be logged in to vote

All reactions

0 replies

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

### gachikuku Jan 9, 2025 Author

|  | [...] |  |

| By the way thank you so much for replying big fan of the this project.  This is not what I'm looking for  mitmproxy blocks request smuggling attacks by default.  Is there a way to disable this?  Currently doing all labs in mitmproxy, don't want to use Burp |

You must be logged in to vote

All reactions

6 replies

@gachikuku

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

#### gachikuku Jan 11, 2025 Author

|  |

10. **VersionEye 2.0**
   URL: https://www.versioneye.com/Python/mitmproxy/0.8
   Snippet: In mitmproxy 7.0.2 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] In mitmproxy 7.0.4 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] Links:

 
 
 

mitmproxy 12.1.1 and below embed python-hyper/h2 ≤ v4.2.0, which has a gap in its HTTP/2 header validation. This enables request smuggling attacks when mitmproxy is in a configuration where it translates HTTP/2 to HTTP/1. For example, this affects reverse proxies to ` backends. It does not affect mitmproxy's regular mode.

All users are encouraged to upgrade to mitmproxy 12.1.2, which includes a fixed version of h2.

More details about the vulnerability itself can be found at .

11. **HTX (http-use-htx) and represention of HTTP headers - Help! - HAProxy community**
   URL: https://discourse.haproxy.org/t/htx-http-use-htx-and-represention-of-http-headers/7482
   Snippet: this issue I was trying to add &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;no option http-use-htx&lt;/code&gt;&lt;/a&gt; to my config but this doesn’t work for HAproxy v.2.x &lt;em&gt;Since the version 2.0-dev3, the HTX is the default mode&lt;/em&gt;&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt; \[WARNING] (23) : parsing \[/opt/haproxy/config/haproxy.cfg:16]: option 'http-use-htx' is deprecated and ignored. The HTX mode is now the only supported mode. &lt;/code&gt;&lt;/pre&gt; [...] &lt;p&gt;So I was able to rewrite specific headers using &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;h1-case-adjust&lt;/code&gt;&lt;/a&gt;:&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt;global h1-case-adjust content-length Content-Length h1-case-adjust location Location h1-case-adjust date Date frontend proxy option h1-case-adjust-bogus-client &lt;/code&gt;&lt;/pre&gt; &lt;p&gt;But this solution it’s not enough for me because I don’t know every header that is used in my [...] &lt;span itemprop="position"&gt;2&lt;/span&gt; &lt;/span&gt; &lt;/div&gt; &lt;div class='post' itemprop="text"&gt; &lt;p&gt;In HTTP2 all headers are lowercase/binary, this information is gone.&lt;/p&gt; &lt;p&gt;And haproxy cannot possibly know if &lt;code&gt;x-private-header&lt;/code&gt; should be &lt;code&gt;X-PRIVATE-Header&lt;/code&gt; or &lt;code&gt;X-pRiVaTe-hEader&lt;/code&gt; .&lt;/p&gt; &lt;p&gt;The long term solution to this is to make servers and clients HTTP compliant.&lt;/p&gt;

12. **HTX (http-use-htx) and represention of HTTP headers : r/haproxy**
   URL: https://www.reddit.com/r/haproxy/comments/tbnn4e/htx_httpusehtx_and_represention_of_http_headers
   Snippet: To resolve this issue I was trying to add no option http-use-htx to my config but this doesn't work for HAproxy v.2.x Since the version 2.0-dev3

13. **HTTP Request Smuggling via Content-Length and Transfer-Encoding Desync (CL-TE) - I am not a… - Medium**
   URL: https://shahjerry33.medium.com/http-request-smuggling-via-content-length-and-transfer-encoding-desync-cl-te-i-am-not-a-83e432f9a926
   Snippet: I found a HTTP Request Smuggling vulnerability in one of the application where its infrastructure was using nginx as a reverse proxy fronting a


[ai-output] 2026-12-01 18:09:10: ## Search Result Snippets (13 results)

1. **HAProxy HTTP request smuggling · GitHub**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.

This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided together:

Request to HAProxy:

2. **HAProxy HTTP request smuggling (CVE-2019-18277) - Nathan Davison**
   URL: https://nathandavison.com/blog/haproxy-http-request-smuggling
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding header remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] The HAProxy bug which allows the malformed Transfer-Encoding header through was fixed in 2.0.6 for those on 2.0.x who need the `no option http-use-htx` config. In 1.9, you should be able to use `option http-use-htx` to switch to the new HTTP decoder which is enabled by default in 2.0, which is not vulnerable to this bug. For those on 1.9 who need to use the legacy decoder or on earlier versions, the commit message  suggests it will be back ported to all maintained versions (which appears to be

3. **MitmProxy Fixes HTTP Request Smuggling attack – TheCyberThrone**
   URL: https://thecyberthrone.in/2022/03/26/mitmproxy-fixes-http-request-smuggling-attack
   Snippet: The bug only works against HTTP/1 services behind mitmproxy, which currently accounts for a very small number of web servers. HTTP/2, the more commonly used protocol, does not rely on the use of Content-Length and Transfer-Encoding headers to determine where a request body ends. [...] Instead, a built-in length field is included in each data frame, and when proxies communicate with backends using HTTP/2, there is little ambiguity on the length of each message. Therefore, this particular request smuggling bug would be ineffective against HTTP/2 services. [...] HTTP/1 services that follow the RFC7230 specification and reject headers with whitespace would also be immune against the request smuggling bug found in mitmproxy. The security bug would also be useless to attackers if the target web application is not vulnerable in some other way.

Advertisements

Services that support HTTP/2 are not configured to use it between the frontend proxy and the backend servers simply because most clients would not notice the difference.

4. **Received both a Transfer-Encoding and a Content-Length header, refusing as recommended in RFC 7230 Section 3.3.3. · Issue #4799 · mitmproxy/mitmproxy · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/issues/4799
   Snippet: > If a message is received with both a Transfer-Encoding and a  
>  Content-Length header field, the Transfer-Encoding overrides the  
>  Content-Length. Such a message might indicate an attempt to  
>  perform request smuggling (Section 9.5) or response splitting  
>  (Section 9.4) and ought to be handled as an error. A sender MUST  
>  remove the received Content-Length field prior to forwarding such  
>  a message downstream. [...] More actions

   Thanks for sharing your workaround! If we find that there are more examples of this in practice, we should add a mitmproxy option that disables this check.

   mitmproxy/mitmproxy/proxy/layers/http/\_http1.py

   Lines 236 to 237 in df32d61

   |  |
   
   | self.request = http1.read\_request\_head(request\_head) |
   | expected\_body\_size = http1.expected\_http\_body\_size(self.request) |

   is where things start to go haywire.
10. ### mhilscommentedon Mar 19, 2022 [...] Issue body actions

Starting with the release of mitmproxy 7.0.3, mitmproxy does not accept requests or responses anymore that include both a `Content-Length` and a `Transfer-Encoding` header. This follows the recommendation in RFC 7230 (emphasis mine):

5. **https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md**
   URL: https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md
   Snippet: The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.
## The HAProxy bug - sending both Transfer-Encoding and Content-Length

6. **HAProxy HTTP request smuggling**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b?permalink_comment_id=6032678
   Snippet: The HAProxy bug - sending both Transfer-Encoding and Content-Length. This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided

7. **Preventing HTTP Request Smuggling: Configuration for NGINX, HAProxy, and Envoy**
   URL: https://www.systemshardening.com/articles/network/request-smuggling-prevention
   Snippet: `# /etc/haproxy/haproxy.cfg global # Enable strict HTTP parsing. This rejects requests with: # - Both Content-Length and Transfer-Encoding # - Malformed chunked encoding # - Duplicate Content-Length with different values # - Spaces in header names tune.h2.max-concurrent-streams 100 defaults mode http option http-keep-alive # Normalize HTTP messages. HAProxy rewrites ambiguous requests # into unambiguous form before forwarding to backends. option httpclose # Close connection on invalid HTTP [...] - CL/TE (Content-Length vs Transfer-Encoding): The front-end uses `Content-Length` to determine the request boundary. The back-end uses `Transfer-Encoding: chunked`. The attacker embeds a second request inside the body that only the back-end sees.
- TE/CL: The inverse. The front-end uses `Transfer-Encoding`, the back-end uses `Content-Length`. [...] `# Place in the http {} block # Detect requests that send both Content-Length and Transfer-Encoding. # RFC 7230 Section 3.3.3: a server MUST treat such messages as malformed. map $http_transfer_encoding $smuggling_block { default 0; "~chunked.,.chunked" 1; # Duplicate chunked values "~,.chunked" 1; # Multiple TE values with chunked } # In the server {} block: server { listen 443 ssl; server_name example.com; if ($smuggling_block) { return 400; } # Reject requests with whitespace-obfuscated

8. **security: reject whitespace in HTTP/1 header names · mitmproxy/mitmproxy@b06fb6d · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/commit/b06fb6d157087d526bd02e7aadbe37c56865c71b
   Snippet: | `58` | `+ raise ValueError(f"Received an invalid header name: {name!r}. Invalid header names may introduce "` |
| `59` | `+ f"request smuggling vulnerabilities. Disable the validate_inbound_headers option "` |
| `60` | `+ f"to skip this security check.")` |
| `61` | `+` |
| `62` | `+ name_lower = name.lower()` |
| `63` | `+ te_found = te_found or name_lower == b"transfer-encoding"` |
| `64` | `+ cl_found = cl_found or name_lower == b"content-length"` |
| `65` | `+` | [...] | `105` | `+ Disabling this option makes mitmproxy vulnerable to HTTP smuggling attacks.` |
| `106` | `+ """,` |
| `107` | `+ )` |
| `101` | `108` |
| `102` | `109` | `async def running(self):` |
| `103` | `110` | `self.master = ctx.master` | [...] | `43` | `75` | `response: Optional[Response] = None` |
| `@@ -101,10 +133,8 @@ def expected_http_body_size(` |
| `101` | `133` | `# a message downstream.` |
| `102` | `134` | `#` |
| `103` | `135` | `if "transfer-encoding" in headers:` |
| `104` | `- if "content-length" in headers:` |
| `105` | `- raise ValueError("Received both a Transfer-Encoding and a Content-Length header, "` |
| `106` | `- "refusing as recommended in RFC 7230 Section 3.3.3. "` |
| `107` | `- "See  for details.")` |

9. **CL.TE Portswigger's lab. · mitmproxy/mitmproxy · Discussion #7462 · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/discussions/7462
   Snippet: |  |

| I think there should be an option for `Transfer-Encoding: chunked` either for the user to add CRLF0 manually or automatically.  This will make much easier executing HTTP request smuggling attacks when using `mtimproxy` when pentesting. |

All reactions

Sign up for free to join this conversation on GitHub. Already have an account? [Sign in to comment](/login?return_ [...] You must be logged in to vote

All reactions

0 replies

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

### mhils Jan 9, 2025 Maintainer

|  |

| mitmproxy blocks request smuggling attacks by default. If you want to forward things as-is,

... [truncated 7868 tokens, 88014 bytes and 829 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 2.0-dev3, the HTX is the default mode&lt;/em&gt;&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt; \[WARNING] (23) : parsing \[/opt/haproxy/config/haproxy.cfg:16]: option 'http-use-htx' is deprecated and ignored. The HTX mode is now the only supported mode. &lt;/code&gt;&lt;/pre&gt; [...] &lt;p&gt;So I was able to rewrite specific headers using &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;h1-case-adjust&lt;/code&gt;&lt;/a&gt;:&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt;global h1-case-adjust content-length Content-Length h1-case-adjust location Location h1-case-adjust date Date frontend proxy option h1-case-adjust-bogus-client &lt;/code&gt;&lt;/pre&gt; &lt;p&gt;But this solution it’s not enough for me because I don’t know every header that is used in my [...] &lt;span itemprop="position"&gt;2&lt;/span&gt; &lt;/span&gt; &lt;/div&gt; &lt;div class='post' itemprop="text"&gt; &lt;p&gt;In HTTP2 all headers are lowercase/binary, this information is gone.&lt;/p&gt; &lt;p&gt;And haproxy cannot possibly know if &lt;code&gt;x-private-header&lt;/code&gt; should be &lt;code&gt;X-PRIVATE-Header&lt;/code&gt; or &lt;code&gt;X-pRiVaTe-hEader&lt;/code&gt; .&lt;/p&gt; &lt;p&gt;The long term solution to this is to make servers and clients HTTP compliant.&lt;/p&gt;

12. **HTX (http-use-htx) and represention of HTTP headers : r/haproxy**
   URL: https://www.reddit.com/r/haproxy/comments/tbnn4e/htx_httpusehtx_and_represention_of_http_headers
   Snippet: To resolve this issue I was trying to add no option http-use-htx to my config but this doesn't work for HAproxy v.2.x Since the version 2.0-dev3

13. **HTTP Request Smuggling via Content-Length and Transfer-Encoding Desync (CL-TE) - I am not a… - Medium**
   URL: https://shahjerry33.medium.com/http-request-smuggling-via-content-length-and-transfer-encoding-desync-cl-te-i-am-not-a-83e432f9a926
   Snippet: I found a HTTP Request Smuggling vulnerability in one of the application where its infrastructure was using nginx as a reverse proxy fronting a


[ai-output] 2026-12-01 18:10:08: # Web Search Results for: mitmproxy 6.0.2 HTTP request smuggling haproxy "no option http-use-htx" Transfer-Encoding Content-Length

## Distilled Content (15 fragments from 13 search results)

### Fragment 1 (Score: 0.97, Lines 259-265)

Snippet: In mitmproxy 7.0.2 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] In mitmproxy 7.0.4 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] Links:

 
 
 

mitmproxy 12.1.1 and below embed python-hyper/h2 ≤ v4.2.0, which has a gap in its HTTP/2 header validation. This enables request smuggling attacks when mitmproxy is in a configuration where it translates HTTP/2 to HTTP/1. For example, this affects reverse proxies to ` backends. It does not affect mitmproxy's regular mode.

### Fragment 2 (Score: 0.96, Lines 14-16)

The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder so it is not affected.

To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would  also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.

### Fragment 3 (Score: 0.95, Lines 74-76)


In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, with an "X"). This could then lead to HTTP request smuggling. A way to test whether this might be the case on an app behind HAProxy would be to issue a request like as outlined in the [HTTP Request Smuggling Reborn](https://portswigger.net/blog/http-desync-attacks-request-smuggling-reborn) research:


### Fragment 4 (Score: 0.92, Lines 220-222)

- TE/CL: The inverse. The front-end uses `Transfer-Encoding`, the back-end uses `Content-Length`. [...] `# Place in the http {} block # Detect requests that send both Content-Length and Transfer-Encoding. # RFC 7230 Section 3.3.3: a server MUST treat such messages as malformed. map $http_transfer_encoding $smuggling_block { default 0; "~chunked.,.chunked" 1; # Duplicate chunked values "~,.chunked" 1; # Multiple TE values with chunked } # In the server {} block: server { listen 443 ssl; server_name example.com; if ($smuggling_block) { return 400; } # Reject requests with whitespace-obfuscated
Content:
Preventing HTTP Request Smuggling: Configuration for NGINX, HAProxy, and Envoy Preventing HTTP Request Smuggling: Configuration for NGINX HAProxy , and Envoy Problem HTTP request smuggling exploits inconsistencies in how chained HTTP processors (reverse proxies, load balancers, backend servers) parse request boundaries. When a front-end proxy and a back-end server disagree on where one request ends and the next begins, an attacker can inject a second request that the front-end never inspects but the back-end processes as legitimate. The core parsing disagreements: CL/TE (Content-Length vs Transfer-Encoding): The front-end uses Content-Length to determine the request boundary. The back-end uses Transfer-Encoding: chunked . The attacker embeds a second request inside the body that only the back-end sees. TE/CL: The inverse. The front-end uses Transfer-Encoding , the back-end uses Content-Length TE/TE (Transfer-Encoding obfuscation): Both servers support Transfer-Encoding , but one fails to parse an obfuscated variant like Transfer-Encoding: chunked\r\nTransfer-Encoding: x or Transfer-Encoding: chunked with extra whitespace. HTTP/2 downgrade smuggling: An HTTP/2 front-end translates requests to HTTP/1.1 for the back-end. The translation can introduce Content-Length or Transfer-Encoding headers that create parsing ambiguity. A single successful smuggling attack can bypass authentication (the smuggled request inherits another user’s session), bypass WAF rules (the WAF inspects the outer request, not the smuggled one), poison web caches, or trigger server-side request forgery. Target systems: Any deployment with two or more HTTP-processing layers: reverse proxy in front of application servers, CDN in front of origin, or load balancer in front of a proxy. Threat Model Adversary: External attacker with HTTP(S) access to any endpoint behind the proxy chain. No authentication required. Access level: Unauthenticated network access. Objective: Bypass authentication or authorization by smuggling requests that inherit another user’s session context. Bypass WAF rules by hiding payloads inside smuggled requests. Poison shared caches so other users receive attacker-controlled responses. Blast radius: All users and all services behind the affected proxy chain. Cache poisoning can affect every visitor to the site until the cache expires or is purged. Configuration NGINX: Eliminating Parsing Ambiguity The most critical NGINX directive for smuggling prevention forces HTTP/1.1 to upstreams with explicit connection handling: # Place in the http {} block of nginx.conf # Force HTTP/1.1 to backends. HTTP/1.0 has ambiguous keep-alive # and chunked encoding behaviour that enables smuggling. # Clear the Connection header to prevent hop-by-hop header # manipulation. This prevents an attacker from injecting # "Connection: Transfer-Encoding" to strip TE from the # forwarded request. # Reject requests with both Content-Length and Transfer-Encoding. # NGINX does this by default in 1.21.1+, but verify your version. # If running an older version, upgrade. Block requests that contain ambiguous headers by adding a request inspection map: # Place in the http {} block # Detect requests that send both Content-Length and Transfer-Encoding. # RFC 7230 Section 3.3.3: a server MUST treat such messages as malformed. "~*chunked.*,.*chunked" 1;     # Duplicate chunked values "~*,.*chunked" 1;              # Multiple TE values with chunked # In the server {} block: # Reject requests with whitespace-obfuscated Transfer-Encoding. # Catches "Transfer-Encoding : chunked" (space before colon). For NGINX as a Kubernetes ingress controller, apply these settings via ConfigMap: # nginx-ingress ConfigMap apiVersion: v1 kind: ConfigMap metadata: name: nginx-configuration namespace: ingress-nginx data: # Force HTTP/1.1 to upstreams proxy-http-version: "1.1" # Use HTTP/2 for client connections (no downgrade smuggling) use-http2: "true" # Strict header parsing enable-strict-validate: "true" HAProxy: Strict HTTP Parsing Mode HAProxy has explicit options that control how ambiguous HTT

### Fragment 5 (Score: 0.90, Lines 45-47)

The request HAProxy sends to the backend has correctly prioritized Transfer-Encoding, and has stripped out the content length and cut off the "X" from the request, which went outside the boundry of the Transfer-Encoding request.

However, in the next request we have a `\x0b` (vertical tab) before the "chunked" string (note: `\x0c` aka form feed also works).

### Fragment 6 (Score: 0.90, Lines 172-174)


Starting with the release of mitmproxy 7.0.3, mitmproxy does not accept requests or responses anymore that include both a `Content-Length` and a `Transfer-Encoding` header. This follows the recommendation in RFC 7230 (emphasis mine):
Content:

### Fragment 7 (Score: 0.90, Lines 342-344)

=== [11] HTX (http-use-htx) and represention of HTTP headers - Help! - HAProxy community ===
URL: https://discourse.haproxy.org/t/htx-http-use-htx-and-represention-of-http-headers/7482
Snippet: this issue I was trying to add &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;no option http-use-htx&lt;/code&gt;&lt;/a&gt; to my config but this doesn’t work for HAproxy v.2.x &lt;em&gt;Since the version 2.0-dev3, the HTX is the default mode&lt;/em&gt;&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt; \[WARNING] (23) : parsing \[/opt/haproxy/config/haproxy.cfg:16]: option 'http-use-htx' is deprecated and ignored. The HTX mode is now the only supported mode. &lt;/code&gt;&lt;/pre&gt; [...] &lt;p&gt;So I was able to rewrite specific headers using &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;h1-case-adjust&lt;/code&gt;&lt;/a&gt;:&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt;global h1-case-adjust content-length Content-Length h1-case-adjust location Location h1-case-adjust date Date frontend proxy option h1-case-adjust-bogus-client &lt;/code&gt;&lt;/pre&gt; &lt;p&gt;But this solution it’s not enough for me because I don’t know every header that is used in my [...] &lt;span itemprop="position"&gt;2&lt;/span&gt; &lt;/span&gt; &lt;/div&gt; &lt;div class='post' itemprop="text"&gt; &lt;p&gt;In HTTP2 all headers are lowercase/binary, this information is gone.&lt;/p&gt; &lt;p&gt;And haproxy cannot possibly know if &lt;code&gt;x-private-header&lt;/code&gt; should be &lt;code&gt;X-PRIVATE-Header&lt;/code&gt; or &lt;code&gt;X-pRiVaTe-hEader&lt;/code&gt; .&lt;/p&gt; &lt;p&gt;The long term solution to this is to make servers and clients HTTP compliant.&lt;/p&gt;


[... reached 10240 byte limit, 8 fragments remaining ...]

## Search Result Snippets (13 results)

1. **HAProxy HTTP request smuggling · GitHub**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.

This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided together:

Request to HAProxy:

2. **HAProxy HTTP request smuggling (CVE-2019-18277) - Nathan Davison**
   URL: https://nathandavison.com/blog/haproxy-http-request-smuggling
   Snippet: In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding header remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this [...] The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] The HAProxy bug which allows the malformed Transfer-Encoding header through was fixed in 2.0.6 for those on 2.0.x who need the `no option http-use-htx` config. In 1.9, you should be able to use `option http-use-htx` to switch to the new HTTP decoder which is enabled by default in 2.0, which is not vulnerable to this bug. For those on 1.9 who need to use the legacy decoder or on earlier versions, the commit message  suggests it will be back ported to all maintained versions (which appears to be

3. **MitmProxy Fixes HTTP Request Smuggling attack – TheCyberThrone**
   URL: https://thecyberthrone.in/2022/03/26/mitmproxy-fixes-http-request-smuggling-attack
   Snippet: The bug only works against HTTP/1 services behind mitmproxy, which currently accounts for a very small number of web servers. HTTP/2, the more commonly used protocol, does not rely on the use of Content-Length and Transfer-Encoding headers to determine where a request body ends. [...] Instead, a built-in length field is included in each data frame, and when proxies communicate with backends using HTTP/2, there is little ambiguity on the length of each message. Therefore, this particular request smuggling bug would be ineffective against HTTP/2 services. [...] HTTP/1 services that follow the RFC7230 specification and reject headers with whitespace would also be immune against the request smuggling bug found in mitmproxy. The security bug would also be useless to attackers if the target web application is not vulnerable in some other way.

Advertisements

Services that support HTTP/2 are not configured to use it between the frontend proxy and the backend servers simply because most clients would not notice the difference.

4. **Received both a Transfer-Encoding and a Content-Length header, refusing as recommended in RFC 7230 Section 3.3.3. · Issue #4799 · mitmproxy/mitmproxy · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/issues/4799
   Snippet: > If a message is received with both a Transfer-Encoding and a  
>  Content-Length header field, the Transfer-Encoding overrides the  
>  Content-Length. Such a message might indicate an attempt to  
>  perform request smuggling (Section 9.5) or response splitting  
>  (Section 9.4) and ought to be handled as an error. A sender MUST  
>  remove the received Content-Length field prior to forwarding such  
>  a message downstream. [...] More actions

   Thanks for sharing your workaround! If we find that there are more examples of this in practice, we should add a mitmproxy option that disables this check.

   mitmproxy/mitmproxy/proxy/layers/http/\_http1.py

   Lines 236 to 237 in df32d61

   |  |
   
   | self.request = http1.read\_request\_head(request\_head) |
   | expected\_body\_size = http1.expected\_http\_body\_size(self.request) |

   is where things start to go haywire.
10. ### mhilscommentedon Mar 19, 2022 [...] Issue body actions

Starting with the release of mitmproxy 7.0.3, mitmproxy does not accept requests or responses anymore that include both a `Content-Length` and a `Transfer-Encoding` header. This follows the recommendation in RFC 7230 (emphasis mine):

5. **https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md**
   URL: https://gist.githubusercontent.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b/raw/haproxy-smuggling.md
   Snippet: The following describes a technique to achieve HTTP request smuggling against infrastructure behind a HAProxy server when using specific configuration around backend connection reuse. This was tested against HAProxy versions 1.7.9, 1.7.11, 1.8.19, 1.8.21, 1.9.10, and 2.0.5. Of all these tested versions, only 2.0.5 was not vulnerable out of the box, although it is when using the `no option http-use-htx` configuration, which reverts back to the legacy HTTP decoder. 2.1 removed the legacy decoder [...] In this case, the Transfer-Encoding is not detected by HAProxy, and so the Content-Length is used (and as such, the `X` is forwarded because it falls within the 6 bytes of body size specified). However, because the Transfer-Encoding remains in the request sent to the backend, it means that if a backend server manages to parse the Transfer-Encoding header and proceeds to treat the request as a TE encoded request, a desync could occur and the backend TCP socket could be poisoned (in this case, [...] To actually exploit HTTP smuggling using the issue described in this writeup, the backend server(s) behind HAProxy would also have to be vulnerable in the sense they too would need to suffer from a bug, but one which parses and accepts a poorly formed Transfer-Encoding header (almost certainly violating RFC7230), and allows HTTP keep-alive.
## The HAProxy bug - sending both Transfer-Encoding and Content-Length

6. **HAProxy HTTP request smuggling**
   URL: https://gist.github.com/ndavison/4c69a2c164b2125cd6685b7d5a3c135b?permalink_comment_id=6032678
   Snippet: The HAProxy bug - sending both Transfer-Encoding and Content-Length. This is how HAProxy handles a request when Transfer-Encoding and Content-Length is provided

7. **Preventing HTTP Request Smuggling: Configuration for NGINX, HAProxy, and Envoy**
   URL: https://www.systemshardening.com/articles/network/request-smuggling-prevention
   Snippet: `# /etc/haproxy/haproxy.cfg global # Enable strict HTTP parsing. This rejects requests with: # - Both Content-Length and Transfer-Encoding # - Malformed chunked encoding # - Duplicate Content-Length with different values # - Spaces in header names tune.h2.max-concurrent-streams 100 defaults mode http option http-keep-alive # Normalize HTTP messages. HAProxy rewrites ambiguous requests # into unambiguous form before forwarding to backends. option httpclose # Close connection on invalid HTTP [...] - CL/TE (Content-Length vs Transfer-Encoding): The front-end uses `Content-Length` to determine the request boundary. The back-end uses `Transfer-Encoding: chunked`. The attacker embeds a second request inside the body that only the back-end sees.
- TE/CL: The inverse. The front-end uses `Transfer-Encoding`, the back-end uses `Content-Length`. [...] `# Place in the http {} block # Detect requests that send both Content-Length and Transfer-Encoding. # RFC 7230 Section 3.3.3: a server MUST treat such messages as malformed. map $http_transfer_encoding $smuggling_block { default 0; "~chunked.,.chunked" 1; # Duplicate chunked values "~,.chunked" 1; # Multiple TE values with chunked } # In the server {} block: server { listen 443 ssl; server_name example.com; if ($smuggling_block) { return 400; } # Reject requests with whitespace-obfuscated

8. **security: reject whitespace in HTTP/1 header names · mitmproxy/mitmproxy@b06fb6d · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/commit/b06fb6d157087d526bd02e7aadbe37c56865c71b
   Snippet: | `58` | `+ raise ValueError(f"Received an invalid header name: {name!r}. Invalid header names may introduce "` |
| `59` | `+ f"request smuggling vulnerabilities. Disable the validate_inbound_headers option "` |
| `60` | `+ f"to skip this security check.")` |
| `61` | `+` |
| `62` | `+ name_lower = name.lower()` |
| `63` | `+ te_found = te_found or name_lower == b"transfer-encoding"` |
| `64` | `+ cl_found = cl_found or name_lower == b"content-length"` |
| `65` | `+` | [...] | `105` | `+ Disabling this option makes mitmproxy vulnerable to HTTP smuggling attacks.` |
| `106` | `+ """,` |
| `107` | `+ )` |
| `101` | `108` |
| `102` | `109` | `async def running(self):` |
| `103` | `110` | `self.master = ctx.master` | [...] | `43` | `75` | `response: Optional[Response] = None` |
| `@@ -101,10 +133,8 @@ def expected_http_body_size(` |
| `101` | `133` | `# a message downstream.` |
| `102` | `134` | `#` |
| `103` | `135` | `if "transfer-encoding" in headers:` |
| `104` | `- if "content-length" in headers:` |
| `105` | `- raise ValueError("Received both a Transfer-Encoding and a Content-Length header, "` |
| `106` | `- "refusing as recommended in RFC 7230 Section 3.3.3. "` |
| `107` | `- "See  for details.")` |

9. **CL.TE Portswigger's lab. · mitmproxy/mitmproxy · Discussion #7462 · GitHub**
   URL: https://github.com/mitmproxy/mitmproxy/discussions/7462
   Snippet: |  |

| I think there should be an option for `Transfer-Encoding: chunked` either for the user to add CRLF0 manually or automatically.  This will make much easier executing HTTP request smuggling attacks when using `mtimproxy` when pentesting. |

All reactions

Sign up for free to join this conversation on GitHub. Already have an account? [Sign in to comment](/login?return_ [...] You must be logged in to vote

All reactions

0 replies

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

### mhils Jan 9, 2025 Maintainer

|  |

| mitmproxy blocks request smuggling attacks by default. If you want to forward things as-is, you need to use . |

You must be logged in to vote

All reactions

0 replies

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

### gachikuku Jan 9, 2025 Author

|  | [...] |  |

| By the way thank you so much for replying big fan of the this project.  This is not what I'm looking for  mitmproxy blocks request smuggling attacks by default.  Is there a way to disable this?  Currently doing all labs in mitmproxy, don't want to use Burp |

You must be logged in to vote

All reactions

6 replies

@gachikuku

Comment options

### Uh oh!

There was an error while loading. Please reload this page.

#### gachikuku Jan 11, 2025 Author

|  |

10. **VersionEye 2.0**
   URL: https://www.versioneye.com/Python/mitmproxy/0.8
   Snippet: In mitmproxy 7.0.2 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] In mitmproxy 7.0.4 and below, a malicious client or server is able to perform HTTP request smuggling attacks through mitmproxy. This means that a malicious client/server could smuggle a request/response through mitmproxy as part of another request/response's HTTP message body. While mitmproxy would only see one request, the target server would see multiple requests. A smuggled request is still captured as part of another request's body, but it does not appear in the request list and does not go [...] Links:

 
 
 

mitmproxy 12.1.1 and below embed python-hyper/h2 ≤ v4.2.0, which has a gap in its HTTP/2 header validation. This enables request smuggling attacks when mitmproxy is in a configuration where it translates HTTP/2 to HTTP/1. For example, this affects reverse proxies to ` backends. It does not affect mitmproxy's regular mode.

All users are encouraged to upgrade to mitmproxy 12.1.2, which includes a fixed version of h2.

More details about the vulnerability itself can be found at .

11. **HTX (http-use-htx) and represention of HTTP headers - Help! - HAProxy community**
   URL: https://discourse.haproxy.org/t/htx-http-use-htx-and-represention-of-http-headers/7482
   Snippet: this issue I was trying to add &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;no option http-use-htx&lt;/code&gt;&lt;/a&gt; to my config but this doesn’t work for HAproxy v.2.x &lt;em&gt;Since the version 2.0-dev3, the HTX is the default mode&lt;/em&gt;&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt; \[WARNING] (23) : parsing \[/opt/haproxy/config/haproxy.cfg:16]: option 'http-use-htx' is deprecated and ignored. The HTX mode is now the only supported mode. &lt;/code&gt;&lt;/pre&gt; [...] &lt;p&gt;So I was able to rewrite specific headers using &lt;a href=" rel="noopener nofollow ugc"&gt;&lt;code&gt;h1-case-adjust&lt;/code&gt;&lt;/a&gt;:&lt;/p&gt; &lt;pre&gt;&lt;code class="lang-auto"&gt;global h1-case-adjust content-length Content-Length h1-case-adjust location Location h1-case-adjust date Date frontend proxy option h1-case-adjust-bogus-client &lt;/code&gt;&lt;/pre&gt; &lt;p&gt;But this solution it’s not enough for me because I don’t know every header that is used in my [...] &lt;span itemprop="position"&gt;2&lt;/span&gt; &lt;/span&gt; &lt;/div&gt; &lt;div class='post' itemprop="text"&gt; &lt;p&gt;In HTTP2 all headers are lowercase/binary, this information is gone.&lt;/p&gt; &lt;p&gt;And haproxy cannot possibly know if &lt;code&gt;x-private-header&lt;/code&gt; should be &lt;code&gt;X-PRIVATE-Header&lt;/code&gt; or &lt;code&gt;X-pRiVaTe-hEader&lt;/code&gt; .&lt;/p&gt; &lt;p&gt;The long term solution to this is to make servers and clients HTTP compliant.&lt;/p&gt;

12. **HTX (http-use-htx) and represention of HTTP headers : r/haproxy**
   URL: https://www.reddit.com/r/haproxy/comments/tbnn4e/htx_httpusehtx_and_represention_of_http_headers
   Snippet: To resolve this issue I was trying to add no option http-use-htx to my config but this doesn't work for HAproxy v.2.x Since the version 2.0-dev3

13. **HTTP Request Smuggling via Content-Length and Transfer-Encoding Desync (CL-TE) - I am not a… - Medium**
   URL: https://shahjerry33.medium.com/http-request-smuggling-via-content-length-and-transfer-encoding-desync-cl-te-i-am-not-a-83e432f9a926
   Snippet: I found a HTTP Request Smuggling vulnerability in one of the application where its infrastructure was using nginx as a reverse proxy fronting a




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/25_session_20261201_3632d/task_react-http12700132974when_using_comp-3Mrr6sut/tool_calls/31_web_search_websearch_mitm_haproxy_hrs/manifest.json)
