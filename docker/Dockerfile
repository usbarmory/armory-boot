FROM ubuntu:24.04

RUN apt-get update -y && apt-get upgrade -y
RUN apt-get install -y \
    cmake gcc gcc-arm-none-eabi gcc-mingw-w64 git gzip libsodium-dev \
    libusb-1.0-0 make pkg-config protobuf-compiler sudo u-boot-tools vim wget

# remove default user as it can interfere with user's UID
RUN userdel -r ubuntu

# create user "builder" with sudo privileges
ARG GID
ARG UID
ARG USER=builder
RUN groupadd --gid ${GID} $USER
RUN useradd --uid ${UID} --gid $USER --shell /bin/bash --home-dir /home/$USER --create-home $USER
RUN echo "builder ALL=(ALL) NOPASSWD: ALL" | tee -a /etc/sudoers

ENV TZ=Europe/Rome
RUN ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone

# install tamago-go
ENV TAMAGO_VERSION="1.27.4"
ENV TAMAGO_CHECKSUM="224142377a00d86a46c669a0904a9f30b3853561471788398ebfc0c703ec3f8f"
RUN wget -O tamago-go.tgz https://github.com/usbarmory/tamago-go/releases/download/tamago-go${TAMAGO_VERSION}/tamago-go${TAMAGO_VERSION}.linux-amd64.tar.gz
RUN echo "${TAMAGO_CHECKSUM} tamago-go.tgz" | sha256sum --strict --check -
RUN tar -C / -xzf tamago-go.tgz && rm tamago-go.tgz

# install habtool
ENV HABTOOL_VERSION="v2025.05.28"
RUN su - $USER -c "/usr/local/tamago-go/bin/go install github.com/usbarmory/crucible/cmd/habtool@${HABTOOL_VERSION}"

ENV GOPATH="/home/${USER}/go"
ENV USBARMORY_GIT="/home/${USER}/usbarmory"
ENV TAMAGO="/usr/local/tamago-go/bin/go"
ENV PATH="${PATH}:${GOPATH}/bin:/usr/local/tamago-go/bin"

USER $USER
WORKDIR /build
