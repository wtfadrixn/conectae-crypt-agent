# Conectaê Crypt Agent

Ferramenta de terminal em Go para criptografar e recuperar arquivos locais com [age](https://github.com/FiloSottile/age). Desenvolvi este projeto para proteger arquivos como backups e documentos antes de armazená-los ou transferi-los. O programa oferece comandos individuais e um painel que monitora pastas de trabalho.

> Este é um dos projetos práticos que desenvolvi com base nos conhecimentos adquiridos no curso **Cisco Introduction to Cybersecurity**, aplicando conceitos de proteção de dados, criptografia de arquivos e tratamento seguro de erros.

## Funcionalidades

- Criptografia de arquivos usando identidade X25519 do `age`.
- Proteção opcional por senha usando scrypt.
- Descriptografia pela chave privada ou pela senha correspondente.
- Painel interativo para monitorar pastas e processar arquivos automaticamente.
- Validação de arquivos, gravação atômica e proteção contra nomes maliciosos no terminal.
- Interface compatível com Windows, Linux e macOS.

## Requisitos

- [Go 1.24.2 ou mais recente](https://go.dev/dl/).
- Um terminal compatível. No Windows, o Windows Terminal oferece a melhor experiência visual.

As dependências reais do projeto são gerenciadas pelo módulo Go. O `package.json` existe apenas como atalho opcional para alguns comandos de desenvolvimento.

## Compilar e testar

```sh
go mod tidy
go test ./...
go build -o crypt-agent ./cmd/crypt-agent
```

No Windows:

```powershell
go build -o crypt-agent.exe ./cmd/crypt-agent
.\crypt-agent.exe
```

Também é possível usar os inicializadores `iniciar.bat` no Windows ou `./iniciar.sh` no Linux/macOS. Se o binário ainda não existir, eles tentam compilá-lo com o Go instalado.

## Uso pela linha de comando

Comece com um arquivo de teste:

```sh
./crypt-agent encrypt exemplo.txt
./crypt-agent decrypt exemplo.txt.age
./crypt-agent key
```

O primeiro comando gera `exemplo.txt.age` ao lado do original. Se já houver um arquivo com o nome de saída, o agente escolhe outro nome. O comando `key` exibe o caminho da chave e a chave pública; a chave privada não é mostrada.

Para proteger um arquivo com senha:

```sh
./crypt-agent encrypt --senha exemplo.txt
```

O programa pede a senha e sua confirmação sem exibi-la. Para recuperar o arquivo, use a mesma senha. O comando `auto` escolhe a operação pela extensão: arquivos `.age` são descriptografados e os demais são criptografados.

Principais comandos:

```text
crypt-agent                         abre o painel e monitora as pastas
crypt-agent encrypt arquivo.pdf     criptografa com a chave local
crypt-agent encrypt --senha arquivo.pdf
crypt-agent decrypt arquivo.pdf.age
crypt-agent auto arquivo            escolhe a ação pela extensão
crypt-agent key                     mostra o caminho e a chave pública
```

## Painel de pastas

Execute o programa sem argumentos para abrir a interface. Use `CRYPT_AGENT_HOME` para escolher o diretório de trabalho.

| Pasta | Função |
| --- | --- |
| `colocar-aqui` | Criptografa arquivos comuns e tenta recuperar arquivos `.age`. |
| `descriptografar` | Aceita arquivos `.age` para recuperação. |
| `resultado` | Recebe os arquivos gerados. |
| `processados` | Guarda a entrada após o processamento bem-sucedido. |

No painel, `a`, `d` e `r` abrem as pastas de entrada, descriptografia e saída. A tecla `s` define a senha da sessão e `x` a remove. Use `--no-animation` para pular a abertura animada.

## Como a proteção funciona

- No modo padrão, o agente gera uma identidade X25519 do `age` e guarda a chave privada em `chave.txt`.
- No Windows, o caminho padrão é `%APPDATA%\ConectaeCrypt\chave.txt`.
- Use `CRYPT_AGENT_KEY_DIR` para definir outro diretório para a chave.
- No modo por senha, o `age` usa scrypt e o arquivo não depende da chave local.
- A saída é escrita primeiro em um arquivo temporário e só é finalizada após a operação ter sucesso.
- Links simbólicos, pastas e arquivos que não sejam arquivos comuns são recusados.

### Atenção

Faça backup de `chave.txt`: arquivos protegidos pela chave não podem ser recuperados sem ela. Da mesma forma, arquivos protegidos por senha não podem ser recuperados se a senha for esquecida.

Os arquivos originais continuam disponíveis em texto claro. No painel, eles são movidos para `processados`. Apague-os com segurança somente depois de verificar o resultado criptografado.

Esta ferramenta não protege contra alguém que já controle o computador ou a conta do usuário, como malware ou keyloggers. Use-a como uma camada de proteção de dados, não como uma solução completa de segurança.

## Estrutura do projeto

```text
cmd/crypt-agent     ponto de entrada
internal/cli        comandos e opções da linha de comando
internal/crypt      integração com age e operações criptográficas
internal/watch      monitoramento e processamento das pastas
internal/tui        painel interativo
internal/splash     animação de abertura
internal/brand      logo e renderização visual
```

## Tecnologias

- Go
- [age](https://github.com/FiloSottile/age)
- Cobra
- Bubble Tea
- Lip Gloss
- go-termimg

## Contexto educacional

O Conectaê Crypt Agent nasceu como uma aplicação prática dos fundamentos estudados no **Cisco Introduction to Cybersecurity**. O projeto transforma conceitos como confidencialidade, proteção de credenciais, criptografia e recuperação de dados em uma ferramenta funcional para uso local.

É um projeto educacional e independente, sem afiliação oficial com a Cisco.
