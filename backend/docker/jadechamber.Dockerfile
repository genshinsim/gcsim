FROM alpine:3.25 AS backend
WORKDIR /
COPY binary/jadechamber /jadechamber
RUN ls -la
RUN chmod +x /jadechamber
ENTRYPOINT ["/jadechamber"]