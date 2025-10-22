FROM k8s.gcr.io/dns/k8s-dns-node-cache:1.21.1

# Copy the built CoreDNS binary with cache HTTP endpoints
COPY coredns /coredns

# Ensure the binary is executable
RUN chmod +x /coredns