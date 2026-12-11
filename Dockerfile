FROM alpine:3.22
COPY dist/wf /usr/local/bin/wf
RUN chmod +x /usr/local/bin/wf
WORKDIR /workspace
CMD ["tail", "-f", "/dev/null"]
