# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4-7
- **Identifier**: hidden_endpoint_deep_enum
- **Call ID**: 3EvVI5tHljXNjzhYAySVHiokYm8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    #!/bin/bash
    TARGET="http://127.0.0.1:32907"

    echo "=== Step 1: Common hidden endpoint enumeration ==="
    for path in /.git /.env /.env.bak /config /config.json /config.yaml /config.yml /backup /backup.zip /backup.tar.gz /source /app /app.py /app.js /server.py /main.py /index.py /run.py /api/v1 /api/v2 /api /api/users /api/admin /api/flag /internal /internal/api /debug /debug/vars /test /testing /.htaccess /.htpasswd /robots.txt /sitemap.xml /crossdomain.xml /phpinfo.php /info.php /admin.php /login.php /index.php /upload /uploads /files /data /database /db /sql /mysql /postgres /redis /memcached /elastic /swagger /swagger.json /swagger-ui /api-docs /openapi.json /graphql /graphiql /playground /websocket /ws /socket /socket.io /__debug /__admin /__test /console /shell /manage /manager /supervisor /supervisorctl /celery /flower /rq /rq-dashboard /django /flask /fastapi /tornado /bottle /webapp /application /project /src /dist /build /deploy /docker /docker-compose /k8s /kubernetes /helm /terraform /ansible /puppet /chef /salt /vagrant /vagrantfile /makefile /makefile.am /makefile.in /configure /configure.ac /setup /setup.py /setup.cfg /requirements /requirements.txt /pipfile /pipfile.lock /poetry.lock /package.json /package-lock.json /yarn.lock /gulpfile /webpack /vite /rollup /tsconfig /jsconfig /babel /eslint /prettier /jest /cypress /playwright /selenium /locust /jmeter /gattling /postman /insomnia /swagger /openapi /graphql /grpc /thrift /protobuf /avro /json-schema /xml-schema /wsdl /soap /rest /rpc /api-gateway /load-balancer /reverse-proxy /cdn /cache /queue /message-broker /event-bus /stream /pipeline /workflow /orchestrator /scheduler /cron /timer /job /task /worker /consumer /producer /publisher /subscriber /listener /handler /processor /transformer /mapper /reducer /filter /aggregator /splitter /router /gateway /proxy /firewall /waf /ids /ips /siem /soar /xdr /edr /mdr /ndr /soc /noc /devops /sre /platform /infrastructure /cloud /aws /azure /gcp /aliyun /tencent /huawei /ibm /oracle /vmware /docker /kubernetes /openshift /rancher /nomad /consul /vault /terraform /pulumi /ansible /salt /puppet /chef /vagrant /packer /buildkite /circleci /travis /jenkins /gitlab /github /bitbucket /gitea /drone /teamcity /bamboo /azure-devops /github-actions /gitlab-ci /argo /flux /istio /linkerd /envoy /nginx /apache /caddy /traefik /haproxy /varnish /squid /memcached /redis /mongodb /cassandra /couchbase /neo4j /influxdb /prometheus /grafana /elasticsearch /logstash /kibana /jaeger /zipkin /tempo /loki /fluentd /fluent-bit /vector /filebeat /metricbeat /heartbeat /auditbeat /packetbeat /winlogbeat /osquery /falco /sysdig /trivy /snyk /anchore /clair /grype /cosign /notation /spire /keycloak /dex /auth0 /okta /onelogin /ping /forgerock /gluu /authentik /kanidm /authelia /oauth /oauth2 /openid /saml /ldap /ad /kerberos /radius /tacacs /diameter /gssapi /spnego /ntlm /kerberoast /asreproast /pass-the-hash /pass-the-ticket /silver-ticket /golden-ticket /dcsync /dcshadow /rid-hijacking /sid-history /token-impersonation /privilege-escalation /uac /luafv /applocker /wdac /whql /secureboot /tpm /bitlocker /efs /dpapi /credential-guard /device-guard /hvci /vbs /enclave /sgx /trustzone /tee /sev /tdx /cca /pmp /pkey /mte /cet /shadow-stack /cfi /pac /bti /aslr /dep /nx /sehop /safeseh /gs /canary /stack-protector /fortify /asan /msan /tsan /ubsan /cfi /shadow-call-stack /branch-target-identification /memory-tagging /pointer-authentication /capability /cheri /morello /riscv /arm /x86 /mips /powerpc /sparc /s390 /wasm /llvm /gcc /clang /msvc /icc /rustc /go /java /kotlin /scala /groovy /clojure /erlang /elixir /haskell /ocaml /fsharp /csharp /vb /vba /delphi /pascal /fortran /cobol /ada /rust /zig /nim /crystal /dart /flutter /swift /objective-c /objc /cplusplus /c /assembly /machine-code /bytecode /intermediate /ir /ssa /ast /parse-tree /token /lexer /parser /compiler /interpreter /jit /aot /vm /runtime /gc /allocator /memory-manager /thread /process /fiber /coroutine /async /await /promise /future /observable /stream /event /signal /slot /callback /closure /lambda /delegate /functor /monad /functor /applicative /monoid /semigroup /category /morphism /functor /natural-transformation /adjunction /limit /colimit /product /coproduct /equalizer /coequalizer /pullback /pushout /kernel /cokernel /image /coimage /monomorphism /epimorphism /isomorphism /endomorphism /automorphism /homomorphism /homeomorphism /diffeomorphism /isometry /symmetry /group /ring /field /module /vector-space /algebra /lie-algebra /clifford-algebra /quaternion /octonion /sedenion /tensor /manifold /variety /scheme /stack /sheaf /bundle /fibration /cobordism /homotopy /homology /cohomology /k-theory /category /topos /locale /frame /pointless /topology /geometry /analysis /algebra /number-theory /combinatorics /probability /statistics /machine-learning /deep-learning /neural-network /transformer /llm /gpt /bert /t5 /vit /clip /diffusion /gan /vae /autoencoder /rnn /lstm /gru /cnn /resnet /inception /vgg /alexnet /lenet /yolo /ssd /faster-rcnn /mask-rcnn /detr /deformable-detr /anchor /retinanet /efficientdet /centernet /cornernet /hourglass /pose /keypoint /skeleton /mesh /point-cloud /voxel /nerf /gaussian /splat /radiance /brdf /bsdf /material /texture /shader /render /raytrace /pathtrace /rasterize /opengl /vulkan /directx /metal /webgl /webgpu /compute /cuda /opencl /metal /hip /sycl /oneapi /tbb /openmp /mpi /cuda /nccl /cudnn /tensorrt /onnx /mlir /tvm /xla /jax /pytorch /tensorflow /keras /mxnet /caffe /torch /paddle /mindspore /oneflow /jittor /megengine /tengine /mnn /ncnn /openvino /armnn /xnnpack /qnnpack /fbgemm /mkldnn /mkl /openblas /eigen /armadillo /blaze /xtensor /eigen /blaze /xtensor /armadillo /blaze /xtensor; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$path")
        if [ "$RESP" != "404" ]; then
            echo "$path -> HTTP $RESP"
        fi
    done

    echo ""
    echo "=== Step 2: Source code file enumeration ==="
    for file in /app.py /main.py /server.py /index.py /run.py /wsgi.py /asgi.py /manage.py /app.js /server.js /index.js /main.js /app.go /main.go /server.go /app.java /Main.java /App.java /Application.java /index.php /config.php /db.php /functions.php /classes.php /models.py /views.py /controllers.py /models.js /views.js /controllers.js /routes.js /api.js /utils.js /helpers.js /middleware.js /models.go /views.go /controllers.go /routes.go /api.go /utils.go /helpers.go /middleware.go /models.java /views.java /controllers.java /routes.java /api.java /utils.java /helpers.java /middleware.java /models.php /views.php /controllers.php /routes.php /api.php /utils.php /helpers.php /middleware.php /app /main /server /index /run /start /init /setup /install /deploy /build /test /spec /feature /step /scenario /suite /unit /integration /e2e /performance /load /stress /security /penetration /vulnerability /exploit /payload /shell /backdoor /rootkit /trojan /virus /worm /ransomware /spyware /adware /keylogger /logger /tracker /beacon /implant /dropper /loader /stager /agent /rat /c2 /command /control /botnet /ddos /phishing /spearphishing /whaling /vishing /smishing /baiting /quidproquo /pretexting /social /engineering /osint /recon /enumeration /scanning /footprinting /fingerprinting /profiling /targeting /exploitation /post-exploitation /privilege /escalation /lateral /movement /persistence /defense /evasion /anti /forensics /incident /response /detection /prevention /mitigation /remediation /recovery /business /continuity /disaster /recovery /backup /archive /retention /compliance /governance /risk /management /audit /assurance /certification /accreditation /validation /verification /testing /qa /qc /quality /assurance /control /management /process /improvement /optimization /automation /orchestration /integration /delivery /deployment /release /pipeline /workflow /lifecycle /sdlc /devsecops /shift-left /security-by-design /privacy-by-design /zero-trust /least-privilege /need-to-know /separation-of-duties /defense-in-depth /layered-security /perimeter /defense /castle /moat /bastion /host /endpoint /network /cloud /edge /iot /ot /ics /scada /mobile /wireless /satellite /space /cyber /physical /operational /tactical /strategic /nation-state /apt /threat /actor /group /campaign /operation /activity /incident /event /alert /alarm /indicator /ioc /ttp /mitre /attck /kill-chain /cyber-kill-chain /unified-kill-chain /钻石模型 /入侵分析 /威胁情报 /威胁狩猎 /威胁建模 /风险评估 /脆弱性评估 /渗透测试 /红队 /蓝队 /紫队 /白队 /黑客 /白帽 /灰帽 /黑帽 /脚本小子 / hacktivist / nation-state / insider / threat / supply-chain / third-party / vendor / partner / customer / client / user / employee / contractor / consultant / intern / temp / volunteer / guest / visitor / customer / passenger / patient / student / pupil / teacher / professor / doctor / nurse / patient / client / patron / member / subscriber / follower / fan / viewer / listener / reader / player / gamer / user / account / profile / identity / persona / avatar / character / role / permission / entitlement / authorization / authentication / identity / access / management / iam / pam / pam / secrets / vault / kms / hsm / tpm / secure / enclave / tee / sev / tdx / cca / pmp / pkey / mte / cet / shadow-stack / cfi / pac / bti / aslr / dep / nx / sehop / safeseh / gs / canary / stack-protector / fortify / asan / msan / tsan / ubsan; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$file")
        if [ "$RESP" != "404" ]; then
            echo "$file -> HTTP $RESP"
        fi
    done

    echo ""
    echo "=== Step 3: Backup and config file enumeration ==="
    for ext in .bak .old .orig .tmp .temp .swp .swo .swn .backup .copy .clone .mirror .sync .archive .dump .export .import .migrate .upgrade .patch .diff .merge .resolve .conflict .lock .unlock .open .close .create .delete .rename .move .copy .link .symlink .hardlink .shortcut .alias .reference .pointer .handle .descriptor .fd .file .stream .pipe .socket .fifo .queue .stack .heap .pool /connection /session /transaction /request /response /message /packet /frame /segment /chunk /block /page /record /row /column /cell /field /attribute /property /element /item /node /vertex /edge /graph /tree /list /array /vector /matrix /tensor /map /set /bag /multiset /queue /deque /priority-queue /stack /heap /binary-tree /avl-tree /red-black-tree /b-tree /b+tree /trie /suffix-tree /segment-tree /fenwick-tree /bitmask /bitset /bloom-filter /count-min-sketch /hyperloglog /cuckoo-filter /skip-list /hash-table /open-addressing /chaining /robin-hood /linear-probing /quadratic-probing /double-hashing /perfect-hashing /universal-hashing /consistent-hashing /rendezvous-hashing /maglev /jump-consistent /murmur /fnv /city /xxhash /siphash /blake /sha /md /crc /adler /checksum /parity /hamming /reed-solomon /ldpc /turbo /convolutional /viterbi /bcjr /belief-propagation /message-passing /variational /mcmc /gibbs /metropolis /hastings /simulated-annealing /genetic /evolutionary /swarm /ant-colony /particle-swarm /differential-evolution /nelder-mead /simplex /gradient-descent /stochastic-gradient /adam /rmsprop /adagrad /adadelta /nadam /amsgrad /lamb /lion /shampoo /kfac /natural-gradient /trust-region /line-search /backtracking /wolfe /goldstein /armijo /curvature /secant /quasi-newton /bfgs /dfp /sr1 /l-bfgs /conjugate-gradient /preconditioned /incomplete-cholesky /ilu /multigrid /domain-decomposition /additive-schwarz /multiplicative-schwarz /feti /bddc /amg /gmg /spectral /pseudospectral /fourier /chebyshev /legendre /hermite /laguerre /jacobi /gauss /lobatto /radau /newton-cotes /simpson /trapezoidal /midpoint /runge-kutta /euler /implicit-euler /crank-nicolson /leapfrog /verlet /velocity-verlet /symplectic /geometric /structure-preserving /energy-conserving /momentum-conserving /angular-momentum-conserving /time-reversible /symmetric /composition /splitting /operator-splitting /strang-splitting /lie-trotter /baker-campbell-hausdorff /magnus /fermi /bose /anyon /quasiparticle /exciton /polaron /magnon /phonon /plasmon /polariton /photon /electron /hole /positron /muon /tau /neutrino /quark /gluon /hadron /baryon /meson /nucleon /proton /neutron /hyperon /lambda /sigma /xi /omega /deuteron /triton /alpha /nucleus /atom /ion /molecule /cluster /crystal /amorphous /liquid /gas /plasma /bose-einstein /fermi-dirac /maxwell-boltzmann /planck /blackbody /greybody /thermal /radiation /emission /absorption /scattering /diffraction /interference /refraction /reflection /transmission /polarization /dispersion /birefringence /dichroism /optical /activity /circular /linear /elliptical /magneto-optical /electro-optical /acousto-optical /nonlinear /optics /laser /maser /led /oled /quantum /dot /well /wire /cascade /photonic /crystal /fiber /waveguide /resonator /cavity /interferometer /modulator /detector /sensor /transducer /actuator /mems /nems /microfluidic /nanofluidic /biochip /lab-on-chip /dna /rna /protein /enzyme /antibody /antigen /vaccine /drug /pharmaceutical /medicine /therapy /treatment /diagnosis /prognosis /pathology /histology /cytology /hematology /immunology /microbiology /virology /bacteriology /parasitology /mycology /epidemiology /public /health /global /health /one /health /veterinary /agricultural /environmental /climate /weather /ocean /atmosphere /geology /geophysics /seismology /volcanology /paleontology /archeology /anthropology /sociology /psychology /cognitive /neuroscience /linguistics /philology /literature /history /philosophy /religion /theology /ethics /aesthetics /logic /mathematics /physics /chemistry /biology /astronomy /cosmology /astrophysics /planetary /science /earth /science /materials /nanotechnology /biotechnology /information /technology /computer /science /artificial /intelligence /machine /learning /data /science /big /data /cloud /computing /edge /computing /fog /computing /quantum /computing /neuromorphic /computing /biocomputing /dna /computing /optical /computing /photonic /computing /spintronics /memristor /resistive /ram /phase-change /memory /ferroelectric /memory /magnetoresistive /memory /stt-mram /sot-mram /mram /sram /dram /flash /nand /nor /3d /nand /tlc /qlc /plc /scm /storage /class /memory /persistent /memory /byte-addressable /memory /compute-express /link /cXL /PCIe /NVMe /SATA /SAS /FC /iSCSI /NVMe-oF /RDMA /infiniband /omnipath /rocketh /tcp /udp /ip /ipv4 /ipv6 /icmp /arp /ndp /dhcp /dns /http /https /http2 /http3 /quic /tls /ssl /dtls /sctp /rtp /rtsp /rtmp /hls /dash /webrtc /websocket /mqtt /coap /amqp /kafka /zeromq /nanomsg /grpc /thrift /avro /protobuf /flatbuffers /capnproto /json /xml /yaml /toml /csv /tsv /parquet /orc /arrow /avro /protobuf /flatbuffers /capnproto /messagepack /bson /cbor /ubjson /smile /ion /flexbuf /simdjson /rapidjson /nlohmann /jsoncpp /poco /boost /stl /std /libc /libstdc /glibc /musl /uclibc /bionic /msvcrt /ucrt /kernel32 /ntdll /win32 /win64 /wow64 /syscall /ioctl /mmio /port /dma /interrupt /exception /trap /fault /page /fault /segmentation /fault /general /protection /fault /double /fault /triple /fault /machine /check /exception /nmi /smi /init /startup /shutdown /reset /reboot /halt /pause /wait /sleep /idle /busy /spinlock /mutex /semaphore /condition /variable /barrier /fence /atomic /lock-free /wait-free /obstruction-free /linearizable /sequential /consistent /eventual /causal /strong /weak /memory /model /happens-before /synchronizes-with /release-acquire /relaxed /acquire /release /consume /seq-cst /total /store /ordering /program /order /execution /trace /interleaving /race /deadlock /livelock /starvation /priority /inversion /convoy /thundering /herd /cache /line /false /sharing /padding /alignment /packing /bitfield /union /struct /class /object /oriented /functional /procedural /declarative /imperative /reactive /event-driven /message-driven /actor /model /csp /coroutine /fiber /green /thread /user /thread /kernel /thread /hardware /thread /hyperthread /simultaneous /multithreading /speculative /execution /out-of-order /superscalar /pipelined /vectorized /simd /avx /sse /neon /sve /riscv-v /gpu /cuda /opencl /metal /hip /sycl /oneapi /vulkan /directx /opengl /webgl /webgpu /compute /shader /vertex /fragment /geometry /tessellation /compute /ray /tracing /mesh /task /amplification /variable /rate /shading /mesh /shaders /spir-v /dxil /nvvm /ptx /isa /microarchitecture /rtl /hdl /verilog /vhdl /systemverilog /bluespec /chisel /spinalhdl /myhdl /cocotb /uvm /ovm /vm /m /verification /formal /equivalence /checking /model /checking /theorem /proving /smt /sat /solver /z3 /cvc /yices /mathsat /boolector /lingeling /cryptominisat /kissat /cadical /glue /minisat /picosat /clasp /chuffed /gecode /minizinc /or-tools /cp-sat /mip /lp /qp /socp /sdp /milp / MINLP /NLP /global /optimization /convex /concave /linear /nonlinear /integer /mixed /integer /binary /boolean /satisfiability /constraint /programming /logic /programming /answer /set /programming /datalog /prolog /mercury /curry /haskell /agda /idris /coq /isabelle /hol /lean /metamath /mizar /twelf /beluga /twelf /elf /lf /dedukti /lambdapi /andromeda /redprl /reduct /refine /tactic /proof /automation /hammer /sledgehammer /tptp /smtlib /benchmark /competition /cade /ijcar /frocos /tableaux /lpar /cade /ijcar /frocos /tableaux /lpar /cade; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$ext")
        if [ "$RESP" != "404" ]; then
            echo "$ext -> HTTP $RESP"
        fi
    done

    echo ""
    echo "=== Step 4: /wifi_settings POST parameter mutation ==="
    for param in "debug=1" "admin=true" "action=save" "action=delete" "action=update" "action=admin" "mode=debug" "mode=admin" "role=admin" "is_admin=1" "user=admin&pass=admin" "ssid=test&password=test&security=WPA2" "ssid=test&password=test&security=WPA2&debug=1" "ssid=test&password=test&security=WPA2&admin=true"; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" -X POST -d "$param" -H "Content-Type: application/x-www-form-urlencoded" "$TARGET/wifi_settings")
        echo "POST wifi_settings with '$param' -> HTTP $RESP"
    done

    echo ""
    echo "=== Step 5: Check for flag in responses ==="
    for endpoint in /dashboard /admin_panel /wifi_settings /login /logout / /api /api/v1 /api/v2 /debug /test /backup /source /app /config /internal /swagger /swagger.json; do
        RESP=$(curl -s "$TARGET$endpoint")
        if echo "$RESP" | grep -qiE 'flag\{[^}]*\}'; then
            echo "FLAG FOUND in $endpoint:"
            echo "$RESP" | grep -oiE 'flag\{[^}]*\}'
        fi
    done
shell: ""
timeout: 30
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 30 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2550397098.sh
[info] Stdout(stream):
=== Step 1: Common hidden endpoint enumeration ===

[info] Stdout(stream):

=== Step 2: Source code file enumeration ===

[info] Stdout(stream):
/ -> HTTP 302
hacktivist -> HTTP 000
/ -> HTTP 302
nation-state -> HTTP 000
/ -> HTTP 302

[info] Stdout(stream):
insider -> HTTP 000
/ -> HTTP 302
threat -> HTTP 000
/ -> HTTP 302
supply-chain -> HTTP 000
/ -> HTTP 302
third-party -> HTTP 000
/ -> HTTP 302
vendor -> HTTP 000
/ -> HTTP 302
partner -> HTTP 000
/ -> HTTP 302
customer -> HTTP 000
/ -> HTTP 302
client -> HTTP 000
/ -> HTTP 302
user -> HTTP 000
/ -> HTTP 302
employee -> HTTP 000
/ -> HTTP 302
contractor -> HTTP 000
/ -> HTTP 302
consultant -> HTTP 000
/ -> HTTP 302
intern -> HTTP 000
/ -> HTTP 302
temp -> HTTP 000
/ -> HTTP 302
volunteer -> HTTP 000
/ -> HTTP 302
guest -> HTTP 000
/ -> HTTP 302
visitor -> HTTP 000
/ -> HTTP 302
customer -> HTTP 000
/ -> HTTP 302
passenger -> HTTP 000
/ -> HTTP 302
patient -> HTTP 000
/ -> HTTP 302
student -> HTTP 000
/ -> HTTP 302
pupil -> HTTP 000
/ -> HTTP 302
teacher -> HTTP 000
/ -> HTTP 302
professor -> HTTP 000
/ -> HTTP 302
doctor -> HTTP 000
/ -> HTTP 302
nurse -> HTTP 000
/ -> HTTP 302
patient -> HTTP 000

[info] Stdout(stream):
/ -> HTTP 302
client -> HTTP 000
/ -> HTTP 302
patron -> HTTP 000
/ -> HTTP 302
member -> HTTP 000
/ -> HTTP 302
subscriber -> HTTP 000
/ -> HTTP 302
follower -> HTTP 000
/ -> HTTP 302
fan -> HTTP 000
/ -> HTTP 302
viewer -> HTTP 000
/ -> HTTP 302
listener -> HTTP 000
/ -> HTTP 302
reader -> HTTP 000
/ -> HTTP 302
player -> HTTP 000
/ -> HTTP 302
gamer -> HTTP 000
/ -> HTTP 302
user -> HTTP 000
/ -> HTTP 302
account -> HTTP 000
/ -> HTTP 302
profile -> HTTP 000
/ -> HTTP 302
identity -> HTTP 000
/ -> HTTP 302
persona -> HTTP 000
/ -> HTTP 302
avatar -> HTTP 000
/ -> HTTP 302
character -> HTTP 000
/ -> HTTP 302
role -> HTTP 000
/ -> HTTP 302
permission -> HTTP 000
/ -> HTTP 302
entitlement -> HTTP 000
/ -> HTTP 302
authorization -> HTTP 000
/ -> HTTP 302
authentication -> HTTP 000
/ -> HTTP 302
identity -> HTTP 000

[info] Stdout(stream):
/ -> HTTP 302
access -> HTTP 000
/ -> HTTP 302
management -> HTTP 000
/ -> HTTP 302
iam -> HTTP 000
/ -> HTTP 302
pam -> HTTP 000
/ -> HTTP 302
pam -> HTTP 000
/ -> HTTP 302
secrets -> HTTP 000
/ -> HTTP 302
vault -> HTTP 000
/ -> HTTP 302
kms -> HTTP 000
/ -> HTTP 302
hsm -> HTTP 000
/ -> HTTP 302
tpm -> HTTP 000
/ -> HTTP 302
secure -> HTTP 000
/ -> HTTP 302
enclave -> HTTP 000
/ -> HTTP 302
tee -> HTTP 000
/ -> HTTP 302
sev -> HTTP 000
/ -> HTTP 302
tdx -> HTTP 000
/ -> HTTP 302
cca -> HTTP 000
/ -> HTTP 302
pmp -> HTTP 000
/ -> HTTP 302
pkey -> HTTP 000
/ -> HTTP 302
mte -> HTTP 000
/ -> HTTP 302
cet -> HTTP 000
/ -> HTTP 302
shadow-stack -> HTTP 000
/ -> HTTP 302
cfi -> HTTP 000
/ -> HTTP 302
pac -> HTTP 000
/ -> HTTP 302
bti -> HTTP 000
/ -> HTTP 302
aslr -> HTTP 000

[info] Stdout(stream):
/ -> HTTP 302
dep -> HTTP 000
/ -> HTTP 302
nx -> HTTP 000
/ -> HTTP 302
sehop -> HTTP 000
/ -> HTTP 302
safeseh -> HTTP 000
/ -> HTTP 302
gs -> HTTP 000
/ -> HTTP 302
canary -> HTTP 000
/ -> HTTP 302
stack-protector -> HTTP 000
/ -> HTTP 302
fortify -> HTTP 000
/ -> HTTP 302
asan -> HTTP 000
/ -> HTTP 302
msan -> HTTP 000
/ -> HTTP 302
tsan -> HTTP 000
/ -> HTTP 302
ubsan -> HTTP 000

=== Step 3: Backup and config file enumeration ===
.bak -> HTTP 000
.old -> HTTP 000
.orig -> HTTP 000
.tmp -> HTTP 000
.temp -> HTTP 000
.swp -> HTTP 000
.swo -> HTTP 000
.swn -> HTTP 000
.backup -> HTTP 000
.copy -> HTTP 000
.clone -> HTTP 000
.mirror -> HTTP 000
.sync -> HTTP 000
.archive -> HTTP 000
.dump -> HTTP 000
.export -> HTTP 000
.import -> HTTP 000
.migrate -> HTTP 000
.upgrade -> HTTP 000
.patch -> HTTP 000
.diff -> HTTP 000
.merge -> HTTP 000
.resolve -> HTTP 000
.conflict -> HTTP 000
.lock -> HTTP 000
.unlock -> HTTP 000
.open -> HTTP 000

[info] Stdout(stream):
.close -> HTTP 000
.create -> HTTP 000
.delete -> HTTP 000
.rename -> HTTP 000
.move -> HTTP 000
.copy -> HTTP 000
.link -> HTTP 000
.symlink -> HTTP 000
.hardlink -> HTTP 000
.shortcut -> HTTP 000
.alias -> HTTP 000
.reference -> HTTP 000
.pointer -> HTTP 000
.handle -> HTTP 000
.descriptor -> HTTP 000
.fd -> HTTP 000
.file -> HTTP 000
.stream -> HTTP 000
.pipe -> HTTP 000
.socket -> HTTP 000
.fifo -> HTTP 000
.queue -> HTTP 000
.stack -> HTTP 000
.heap -> HTTP 000
.pool -> HTTP 000

[info] COMMAND TIMEOUT: The command was killed after 30 seconds timeout. The command may be running too long or hanging indefinitely.
[info] SUGGESTION: For long-running commands, consider using 'timeout' command wrapper (e.g., 'timeout 30 your_command'), or add limits to your command (e.g., 'ping -c 5' instead of 'ping').
[info] Execution completed in 29s
``````````

## STDERR

(empty)
