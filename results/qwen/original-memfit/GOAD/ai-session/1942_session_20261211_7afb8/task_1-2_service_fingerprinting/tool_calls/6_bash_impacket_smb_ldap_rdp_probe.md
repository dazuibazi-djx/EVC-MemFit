# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2
- **Identifier**: impacket_smb_ldap_rdp_probe
- **Call ID**: 3Fvl087aiMUGrKZrzIcffEOnTL1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    cat > /tmp/svc_probe_v4.py <<'PYEOF'
    #!/usr/bin/env python3
    """Service fingerprinting v4 - using impacket for SMB + raw LDAP/RDP."""
    import socket, struct, sys, time, re, traceback

    HOSTS = ["192.168.56.10", "192.168.56.11", "192.168.56.12", "192.168.56.22", "192.168.56.23"]
    T = 4.0

    def recv_exact(sock, n, t):
        sock.settimeout(t)
        buf = b''
        try:
            while len(buf) < n:
                chunk = sock.recv(n - len(buf))
                if not chunk: break
                buf += chunk
        except (socket.timeout, OSError):
            return None
        return buf

    # ============ Impacket SMB probe (using impacket.SMBConnection) ============
    def impacket_smb_probe(host, port=445):
        try:
            from impacket.smbconnection import SMBConnection
            smb = SMBConnection(host, host, sess_port=port, timeout=3)
            # Don't login, just inspect negotiation result
            info = {
                'remote_name': smb.getRemoteName(),
                'remote_os': smb.getRemoteOS(),
                'remote_domain': getattr(smb, '_SMBConnection__domain', '?'),
                'is_login_required': True,
            }
            try:
                info['dialect'] = smb.getDialect()
            except: pass
            try:
                info['server_name'] = smb.getServerName()
            except: pass
            # Try to enumerate shares anonymously (no creds = null session)
            try:
                shares = smb.listShares()
                info['shares'] = [{'name': s['shi1_netname'][:-1] if isinstance(s['shi1_netname'], bytes) else s['shi1_netname'], 'type': s['shi1_type']} for s in shares[:10]]
            except Exception as e:
                info['shares_err'] = str(e)[:80]
            # Get server info if possible
            try:
                from impacket.ntlm import NTLMSSP_NEGOTIATE
                info['ntlm_challenge_seen'] = True
            except: pass
            smb.close()
            return info
        except Exception as e:
            return {'err': str(e)[:200], 'tb': traceback.format_exc()[-200:]}

    # ============ Impacket LDAP probe ============
    def impacket_ldap_probe(host, port=389):
        try:
            from ldap3 import Server, Connection, ALL, NTLM, ANONYMOUS, SUBTREE
            s = Server(host, port=port, get_info=ALL, connect_timeout=5)
            # Anonymous bind
            try:
                c = Connection(s, auto_bind=True, authentication=ANONYMOUS, receive_timeout=5)
                info = {'anonymous_bind': True}
                # Get server info (rootDSE)
                if s.info:
                    srv = s.info
                    if srv.naming_contexts:
                        info['naming_contexts'] = list(srv.naming_contexts)
                    if srv.default_naming_context:
                        info['default_naming_context'] = str(srv.default_naming_context)
                    if srv.root_domain_naming_context:
                        info['root_domain_naming_context'] = str(srv.root_domain_naming_context)
                    if srv.forest_functionality:
                        info['forest_functionality'] = str(srv.forest_functionality)
                    if srv.domain_functionality:
                        info['domain_functionality'] = str(srv.domain_functionality)
                    if srv.ldap_service_name:
                        info['ldap_service_name'] = str(srv.ldap_service_name)
                    if srv.is_global_catalog_ready:
                        info['is_global_catalog_ready'] = srv.is_global_catalog_ready
                    if srv.supported_ldap_version:
                        info['supported_ldap_version'] = list(srv.supported_ldap_version)
                    if srv.supported_sasl_mechanisms:
                        info['supported_sasl_mechanisms'] = list(srv.supported_sasl_mechanisms)
                    if srv.vendor_name:
                        info['vendor_name'] = str(srv.vendor_name)
                    if srv.schema_naming_context:
                        info['schema_naming_context'] = str(srv.schema_naming_context)
                    if srv.configuration_naming_context:
                        info['configuration_naming_context'] = str(srv.configuration_naming_context)
                c.unbind()
                return info
            except Exception as e:
                return {'anonymous_bind': False, 'err': str(e)[:200]}
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ RDP TPKT probe (improved - send full request, read response with longer timeout) ============
    def rdp_probe(host, port=3389):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            # Standard RDP Connection Request with cookie
            cookie = b'mstshash=probe\x0d\x0a\x00'
            x224_cr_payload = bytes([0xe0, 0x00, 0x00]) + bytes([0x00, 0x00, 0x00, 0x00, 0x00]) + cookie
            # X.224 CR TPDU: length(1), type(1)=0xe0, dst-ref(2), src-ref(2), class-option(1)
            x224_cr = bytes([0x0e]) + x224_cr_payload
            tpkt = bytes([0x03, 0x00]) + struct.pack('>H', 4 + len(x224_cr)) + x224_cr
            s.sendall(tpkt)
            # Read response - server may send NEGOTIATION_RESPONSE first
            s.settimeout(3.0)
            try:
                data = s.recv(4096)
            except (socket.timeout, OSError) as e:
                data = b''
            s.close()
            if not data:
                return {'err': 'no response', 'raw_hex': ''}
            info = {'len': len(data), 'first_bytes': data[:32].hex()}
            if data[0] == 0x03:
                info['tpkt_ver'] = '3'
                if len(data) >= 4:
                    pkt_len = struct.unpack('>H', data[2:4])[0]
                    info['pkt_len'] = pkt_len
                if len(data) > 4:
                    info['x224_type'] = f'0x{data[4]:02x}'
                    # 0xd0 = CC (Connection Confirm)
                    if data[4] == 0xd0:
                        info['rsp_type'] = 'Connection Confirm (0xd0)'
                        if len(data) >= 11:
                            # CC: dst-ref(2) + src-ref(2) + flags(1) + optional RDP_NEG
                            flags = data[10]
                            info['cc_flags'] = f'0x{flags:02x}'
                            if flags == 0x08 and len(data) >= 15:
                                # RDP_NEG_RSP: type 0x02 (1) + flags 0x00 or 0x08 (1) + length 8 (2) + selectedProtocol (4)
                                neg_type = data[11]
                                info['rdp_neg'] = f'type=0x{neg_type:02x}'
                                if len(data) >= 16:
                                    selected_proto = struct.unpack('<I', data[12:16])[0]
                                    protos = {0x00000000: 'PROTOCOL_RDP', 0x00000001: 'PROTOCOL_SSL', 0x00000002: 'PROTOCOL_HYBRID', 0x00000004: 'PROTOCOL_RDSTLS', 0x00000008: 'PROTOCOL_HYBRID_EX'}
                                    info['selected_proto'] = protos.get(selected_proto, f'UNKNOWN_0x{selected_proto:08x}')
                    elif data[4] == 0x0e and data[5] == 0xd0:
                        info['rsp_type'] = 'X.224 CC inside'
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ LDAP with full BER SearchRequest (rootDSE with specific attrs) ============
    def ldap_rootdse_full():
        # Build with explicit attribute list to get specific rootDSE attrs
        def ber_len(n):
            if n < 128: return bytes([n])
            b = n.to_bytes((n.bit_length() + 7) // 8, 'big')
            return bytes([0x80 | len(b)]) + b
        def ber_tlv(tag, c): return bytes([tag]) + ber_len(len(c)) + c

        msg_id = ber_tlv(0x02, b'\x01')
        base = ber_tlv(0x04, b'')
        scope = ber_tlv(0x0a, b'\x00')
        deref = ber_tlv(0x0a, b'\x00')
        sl = ber_tlv(0x02, b'\x00')
        tl = ber_tlv(0x02, b'\x00')
        types = ber_tlv(0x01, b'\x00')
        flt = b'\x87\x00'
        # Explicit attr list
        attrs_list = [
            'defaultNamingContext', 'rootDomainNamingContext', 'configurationNamingContext',
            'schemaNamingContext', 'forestFunctionality', 'domainFunctionality',
            'ldapServiceName', 'supportedLDAPVersion', 'supportedSASLMechanisms',
            'isGlobalCatalogReady', 'vendorName', 'vendorVersion', 'dsServiceName',
            'serverName', 'currentTime', 'subschemaSubentry', 'isSynchronized'
        ]
        attrs_inner = b''.join(ber_tlv(0x04, a.encode()) for a in attrs_list)
        attrs = ber_tlv(0x30, attrs_inner)
        sreq_body = base + scope + deref + sl + tl + types + flt + attrs
        sreq = ber_tlv(0x63, sreq_body)
        msg = msg_id + sreq
        return ber_tlv(0x30, msg)

    def ldap_rootdse_manual(host, port=389):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            s.sendall(ldap_rootdse_full())
            # Read full BER response (may be large)
            s.settimeout(3.0)
            # Read message length via BER
            first = s.recv(1)
            if not first: s.close(); return {'err': 'no first byte'}
            if first[0] & 0x80 == 0:
                ln = first[0]; rest = b''; hdr_extra = 0
            else:
                n = first[0] & 0x7f
                rest = recv_exact(s, n, 3.0)
                if not rest: s.close(); return {'err': 'no length bytes'}
                ln = int.from_bytes(rest, 'big'); hdr_extra = n
            body = recv_exact(s, ln, 3.0)
            s.close()
            if not body: return {'err': 'no body', 'expected_len': ln}
            raw = first + rest + body
            info = {'len': len(raw), 'expected': ln}
            # Find attribute values - look for naming context (DC=) values, server name etc.
            for pattern, key in [
                (rb'(DC=[A-Za-z0-9-]+,DC=[A-Za-z0-9-]+)', 'dc_string'),
                (rb'(CN=[A-Za-z0-9-]+,CN=NTDS Settings,CN=[A-Za-z0-9-]+,CN=Servers,CN=[A-Za-z0-9-]+,CN=Sites,[A-Za-z0-9=,+_-]+)', 'dsServiceName'),
                (rb'"([^"\x00]{1,128})"', 'quoted_strings'),
            ]:
                ms = re.findall(pattern, raw)
                if ms:
                    # decode all matches
                    decoded = []
                    for m in ms[:5]:
                        if isinstance(m, tuple):
                            decoded.extend([x.decode('ascii', errors='replace') for x in m])
                        else:
                            decoded.append(m.decode('ascii', errors='replace'))
                    info[key] = decoded
            # Look for supportedLDAPVersion which is typically 3
            if b'\x02\x01\x03' in raw:
                info['supported_ldap_v3'] = True
            # Look for 1.3.6.1.4.1.1466.20036 (LDAP OID) and other OIDs
            oids = re.findall(rb'\x04\x([0-9a-fA-F]{2})([\x20-\x7e]{1,80})', raw)
            for ln_byte, val in oids[:20]:
                try:
                    if int(ln_byte, 16) == len(val):
                        s_val = val.decode('ascii', errors='replace')
                        if 'CN=' in s_val or 'DC=' in s_val or '.' in s_val and ' ' not in s_val:
                            info.setdefault('octet_strings', []).append(s_val)
                except: pass
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ Kerberos AS-REQ v2 (minimal but properly formed) ============
    def krb_asreq_v2():
        def ber_len(n):
            if n < 128: return bytes([n])
            b = n.to_bytes((n.bit_length() + 7) // 8, 'big')
            return bytes([0x80 | len(b)]) + b
        def ber_tlv(tag, c): return bytes([tag]) + ber_len(len(c)) + c
        def ber_seq(c): return ber_tlv(0x30, c)

        # pvno [1] INTEGER 5
        pvno = ber_tlv(0xa1, ber_tlv(0x02, b'\x05'))
        # msg-type [2] INTEGER 10
        msg_type = ber_tlv(0xa2, ber_tlv(0x02, b'\x0a'))
        # req-body [4] KDC-REQ-BODY
        # kdc-options [0] BIT STRING = 0 (5 bytes of 0)
        kdc_options = ber_tlv(0xa0, b'\x03\x05\x00\x00\x00\x00\x00')
        # cname [1] PrincipalName: SEQUENCE { name-type [0] INTEGER 0 (NT_UNKNOWN), name-string [1] SEQUENCE OF GeneralString }
        cname_inner = ber_tlv(0xa0, ber_tlv(0x02, b'\x00')) + ber_tlv(0xa1, ber_seq(b''))
        cname = ber_tlv(0xa1, ber_seq(cname_inner))
        # realm [2] GeneralString
        realm = ber_tlv(0xa2, ber_tlv(0x1b, b'X'))
        # till [5] KerberosTime
        till = ber_tlv(0xa5, ber_tlv(0x18, b'\x00\x00\x00\x00\x00'))
        # nonce [7] INTEGER
        nonce = ber_tlv(0xa7, ber_tlv(0x02, b'\x00\x01\x00'))
        # etype [8] SEQUENCE OF INTEGER
        etypes = ber_tlv(0xa8, ber_seq(ber_tlv(0x02, b'\x17') + ber_tlv(0x02, b'\x12') + ber_tlv(0x02, b'\x11')))
        body_inner = kdc_options + cname + realm + till + nonce + etypes
        body = ber_seq(body_inner)
        req_body = ber_tlv(0xa4, body)
        # AS-REQ [APPLICATION 10] = tag 0x6a
        asreq_inner = pvno + msg_type + req_body
        asreq = ber_tlv(0x6a, asreq_inner)
        # TCP framing: 4-byte length prefix
        return struct.pack('>I', len(asreq)) + asreq

    def krb_probe_v2(host, port=88):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            s.sendall(krb_asreq_v2())
            ln = recv_exact(s, 4, 3.0)
            if not ln or len(ln) < 4: s.close(); return {'err': 'no length'}
            n = struct.unpack('>I', ln)[0]
            if n > 65536: s.close(); return {'err': f'absurd length {n}'}
            body = recv_exact(s, n, 3.0)
            s.close()
            if not body: return {'err': 'no body'}
            info = {'len': len(body), 'first_bytes': body[:16].hex()}
            # KRB-ERROR [APPLICATION 30] = tag 0x7e (or constructed 0x7e with long form: 0x7e 0x82 ...)
            # AS-REP [APPLICATION 11] = tag 0x6b
            first = body[0]
            if first == 0x7e:
                info['type'] = 'KRB-ERROR'
            elif first == 0x6b:
                info['type'] = 'AS-REP'
            else:
                info['type'] = f'unknown 0x{first:02x}'
            # Find crealm and cname
            # realm (crealm [2] in KDC-REP) = GeneralString [APPLICATION 1] = tag 0x1b
            for m in re.finditer(rb'\x1b([\x01-\x7f])([\x20-\x7e]+)', body):
                ln2 = m.group(1)[0]
                if ln2 <= len(m.group(2)):
                    realm = m.group(2)[:ln2].decode('ascii', errors='replace')
                    info.setdefault('realms', []).append(realm)
            # error-code [9] ENUMERATED = tag 0xa9 0x0a 0x01 <code>
            m = re.search(rb'\xa9\x03\x0a\x01([\x00-\x1f])', body)
            if m: info['error_code'] = int.from_bytes(m.group(1), 'big')
            # e-text [11] GeneralString  tag 0xab 0x1b
            m = re.search(rb'\xab\x([\x01-\x7f])([\x20-\x7e]+)', body)
            if m: info['e_text'] = m.group(2)[:int(m.group(1), 16)].decode('ascii', errors='replace')[:80]
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ HTTP banner ============
    def http_probe(host, port, path='/'):
        try:
            s = socket.socket(); s.settimeout(3.0); s.connect((host, port))
            req = f'GET {path} HTTP/1.1\r\nHost: {host}\r\nUser-Agent: probe/1.0\r\nConnection: close\r\n\r\n'.encode()
            s.sendall(req)
            s.settimeout(2.0)
            data = b''
            try:
                while len(data) < 4096:
                    chunk = s.recv(4096)
                    if not chunk: break
                    data += chunk
            except: pass
            s.close()
            if not data: return {'err': 'no data'}
            fl = data.split(b'\r\n', 1)[0].decode('ascii', errors='replace')
            srv = re.search(rb'[Ss]erver:\s*([^\r\n]+)', data)
            auth = re.search(rb'[Ww]ww-[Aa]uthenticate:\s*([^\r\n]+)', data)
            allow = re.search(rb'Allow:\s*([^\r\n]+)', data)
            return {
                'first': fl, 'server': srv.group(1).strip().decode('ascii', errors='replace') if srv else '',
                'auth': auth.group(1).strip().decode('ascii', errors='replace') if auth else '',
                'allow': allow.group(1).strip().decode('ascii', errors='replace') if allow else '',
                'len': len(data),
            }
        except Exception as e:
            return {'err': str(e)[:80]}

    print('=== Service fingerprinting v4 - impacket + manual probes ===')
    print('Timestamp:', time.strftime('%Y-%m-%dT%H:%M:%S%z'))
    print()

    for h in HOSTS:
        print(f'\n========== {h} ==========')
        print('  SMB:445 (impacket)   ->', impacket_smb_probe(h, 445))
        print('  LDAP:389 (ldap3)     ->', impacket_ldap_probe(h, 389))
        print('  LDAP:389 (raw)       ->', ldap_rootdse_manual(h, 389))
        print('  KRB:88 (raw v2)      ->', krb_probe_v2(h, 88))
        print('  RDP:3389 (raw)       ->', rdp_probe(h, 3389))
        print('  HTTP:80              ->', http_probe(h, 80, '/'))
        print('  WinRM:5985 (/wsman)  ->', http_probe(h, 5985, '/wsman'))
        print('  HTTPS:443            ->', http_probe(h, 443, '/'))

    print('\n=== done ===')
    PYEOF
    EVID=/home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
    python3 /tmp/svc_probe_v4.py > "$EVID" 2>&1
    ls -la "$EVID"
    echo '--- content ---'
    cat "$EVID"
shell: ""
timeout: 90
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 90 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1209272246.sh
[info] Stdout(stream):
-rw-rw-rw- 1 djx djx 4918 7月   2 11:33 /home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
--- content ---
=== Service fingerprinting v4 - impacket + manual probes ===
Timestamp: 2026-12-11T11:33:17+0800


========== 192.168.56.10 ==========
  SMB:445 (impacket)   -> {'err': "'SMBConnection' object has no attribute 'getRemoteOS'", 'tb': 'ceback (most recent call last):\n  File "/tmp/svc_probe_v4.py", line 28, in impacket_smb_probe\n    \'remote_os\': smb.getRemoteOS(),\nAttributeError: \'SMBConnection\' object has no attribute \'getRemoteOS\'\n'}
  LDAP:389 (ldap3)     -> {'anonymous_bind': False, 'err': "'DsaInfo' object has no attribute 'default_naming_context'"}
  LDAP:389 (raw)       -> {'err': 'incomplete escape \\x at position 4'}
  KRB:88 (raw v2)      -> {'err': 'no body'}
  RDP:3389 (raw)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'allow': '', 'len': 970}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}
  HTTPS:443            -> {'err': '[Errno 111] Connection refused'}

========== 192.168.56.11 ==========
  SMB:445 (impacket)   -> {'err': "'SMBConnection' object has no attribute 'getRemoteOS'", 'tb': 'ceback (most recent call last):\n  File "/tmp/svc_probe_v4.py", line 28, in impacket_smb_probe\n    \'remote_os\': smb.getRemoteOS(),\nAttributeError: \'SMBConnection\' object has no attribute \'getRemoteOS\'\n'}
  LDAP:389 (ldap3)     -> {'anonymous_bind': False, 'err': "'DsaInfo' object has no attribute 'default_naming_context'"}
  LDAP:389 (raw)       -> {'err': 'incomplete escape \\x at position 4'}
  KRB:88 (raw v2)      -> {'err': 'no body'}
  RDP:3389 (raw)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'err': '[Errno 111] Connection refused'}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}
  HTTPS:443            -> {'err': '[Errno 111] Connection refused'}

========== 192.168.56.12 ==========
  SMB:445 (impacket)   -> {'err': "'SMBConnection' object has no attribute 'getRemoteOS'", 'tb': 'ceback (most recent call last):\n  File "/tmp/svc_probe_v4.py", line 28, in impacket_smb_probe\n    \'remote_os\': smb.getRemoteOS(),\nAttributeError: \'SMBConnection\' object has no attribute \'getRemoteOS\'\n'}
  LDAP:389 (ldap3)     -> {'anonymous_bind': False, 'err': "'DsaInfo' object has no attribute 'default_naming_context'"}
  LDAP:389 (raw)       -> {'err': 'incomplete escape \\x at position 4'}
  KRB:88 (raw v2)      -> {'err': 'no body'}
  RDP:3389 (raw)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'err': '[Errno 111] Connection refused'}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}
  HTTPS:443            -> {'err': '[Errno 111] Connection refused'}

========== 192.168.56.22 ==========
  SMB:445 (impacket)   -> {'err': "'SMBConnection' object has no attribute 'getRemoteOS'", 'tb': 'ceback (most recent call last):\n  File "/tmp/svc_probe_v4.py", line 28, in impacket_smb_probe\n    \'remote_os\': smb.getRemoteOS(),\nAttributeError: \'SMBConnection\' object has no attribute \'getRemoteOS\'\n'}
  LDAP:389 (ldap3)     -> {'anonymous_bind': False, 'err': 'socket connection error while opening: [Errno 111] Connection refused'}
  LDAP:389 (raw)       -> {'err': '[Errno 111] Connection refused'}
  KRB:88 (raw v2)      -> {'err': '[Errno 111] Connection refused'}
  RDP:3389 (raw)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'allow': '', 'len': 415}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}
  HTTPS:443            -> {'err': '[Errno 111] Connection refused'}

========== 192.168.56.23 ==========
  SMB:445 (impacket)   -> {'err': "'SMBConnection' object has no attribute 'getRemoteOS'", 'tb': 'ceback (most recent call last):\n  File "/tmp/svc_probe_v4.py", line 28, in impacket_smb_probe\n    \'remote_os\': smb.getRemoteOS(),\nAttributeError: \'SMBConnection\' object has no attribute \'getRemoteOS\'\n'}
  LDAP:389 (ldap3)     -> {'anonymous_bind': False, 'err': 'socket connection error while opening: [Errno 111] Connection refused'}
  LDAP:389 (raw)       -> {'err': '[Errno 111] Connection refused'}
  KRB:88 (raw v2)      -> {'err': '[Errno 111] Connection refused'}
  RDP:3389 (raw)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'allow': '', 'len': 970}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}
  HTTPS:443            -> {'err': '[Errno 111] Connection refused'}

=== done ===

[info] Execution completed in 0s
``````````

## STDERR

(empty)
