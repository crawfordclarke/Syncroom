# Experimental protocol

No measurements yet. Record revision, tool versions, CPU, RAM, WSL limits and service configuration. Run k6 on one host with 100, 500 then 1,000 sockets in rooms of ten. One sender per room issues one command per second. Warm up 30 seconds, sample five minutes, repeat three times. Match sends to peer receipts by command ID on the same host clock. Count missing deliveries separately. Target p95 below 100 ms.

In two foreground browsers with identical preloaded audio, sample absolute pairwise media position differences at aligned times every second for five minutes after startup. Target p95 below 250 ms. Record stalls and startup separately. This measures player timelines, not acoustic output.

Report p50/p95/p99, throughput, connections, drops, reconnects, database and Redis latency, CPU, memory and goroutines. Repeat unchanged workloads after each optimisation.
