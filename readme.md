# O que é gRPC

• PC(Google Remote Procedure Call) é um framework opne-source de RPC.

• Facolita  a comunicação entre serviços de forma eficiente e de alta performacce.

• Ultilizando HTTP/2 para transporte, Protocol Buffers (Protobufs) para serialização de 
  mensagens e fornece suporte nativo para diversad linguagens de programaçãao.

# O que são Protobufs ?

• Protobufs é um mecanismo de serialização de dados estruturados desenvolvido pela google.
• Oferece uma maneira eficiente e flexivel de definir e trocar dados entre serviços.
• Arquivos proto são usados para definir a estrutura dos dados e as interfaces de serviços.

======================================================================================================

## CONFIGURANDO AMBIENTE GO

```go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

export PATH="$PATH:$(go env GOAPATH)/bin"
```

## comando para gerar o codigo proto 

```go
cd unary-grpc/pb

protoc --go_out=. --go-grpc_out=. user.proto
```