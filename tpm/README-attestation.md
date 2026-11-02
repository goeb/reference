# TPM quote

This shows a way to make a TPM attest to the state of the platform (measured in
PCR registers).

We're using swtpm for the sake of the example.

## Start swtpm

```bash
# Create a directory for storing the TPM state
mkdir mytpm0
swtpm socket --server type=unixio,path=mytpm0/swtpm-sock \
             --ctrl type=unixio,path=mytpm0/swtpm-sock.ctrl,mode=0600 \
             --tpmstate dir=mytpm0 \
             --tpm2 \
             --flags not-need-init,startup-clear
```

## Configure tpm2 tools

In another terminal, set `TPM2TOOLS_TCTI` to use our swtpm instance:
```bash
export TPM2TOOLS_TCTI="swtpm:path=mytpm0/swtpm-sock"
```
... be sure to use the correct path to the tpm state directory (see section above).


## Measure things into the PCR registers of the TPM

```bash
# Initial values
tpm2_pcrread sha256:0,16
# Ouput:
#   sha256:
#     0 : 0x0000000000000000000000000000000000000000000000000000000000000000
#     16: 0x0000000000000000000000000000000000000000000000000000000000000000

# Extend PCR 0
tpm2_pcrextend 0:sha256=e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855

# New values
tpm2_pcrread sha256:0,16
# Ouput:
#   sha256:
#     0 : 0x1C9ECEC90E28D2461650418635878A5C91E49F47586ECF75F2B0CBB94E897112
#     16: 0x0000000000000000000000000000000000000000000000000000000000000000
```

## Interact with this swtpm instance

Create a SRK and a key:
```bash
# Create keys
tpm2_createprimary -c srk.ctx
tpm2_create --parent-context srk.ctx --public key.pub --private key.priv

# Prevent TPM Error TPM2_RC_OBJECT_MEMORY (0x00000902) (running out of memory)
tpm2_flushcontext -t

# Load the key into the TPM
tpm2_load --parent-context srk.ctx \
          --public key.pub \
          --private key.priv \
          --key-context key.ctx
```

Have the TPM make a quote:
```bash
tpm2_quote --key-context key.ctx \
           --pcr-list sha256:0,16 \
           --message msg.dat \
           --signature msg.sig \
           --qualification 010203
```

Check the quote and inspect artifacts (no TPM needed at this point):
```bash
tpm2_checkquote --public key.pub \
                --message msg.dat \
                --signature msg.sig \
                --qualification 010203

tpm2_print --type TPMS_ATTEST msg.dat
# Ouput:
# magic: ff544347
# type: 8018
# qualifiedSigner: 000b8105641e06dbadb71e9e9a3c830acc5e29469417255d897dc4c04cf85d2ab848
# extraData: 010203
# clockInfo:
#   clock: 181580
#   resetCount: 2431345721
#   restartCount: 1248653749
#   safe: 1
# firmwareVersion: eb65af9169fd9fa1
# attested:
#   quote:
#     pcrSelect:
#       count: 1
#       pcrSelections:
#         0:
#           hash: 11 (sha256)
#           sizeofSelect: 3
#           pcrSelect: 010001
#     pcrDigest: 019b5c24d58f5d6c3483f13629fe21528c23fed5bd4342f2cc56d2b39b889cee
```

... where:
- `pcrSelect` is a bit string telling which PCR are selected
- `pcrDigest` is sha256(pcr[0] || pcr[16])

More verifications:
```bash
pcr-extend "" \
    1C9ECEC90E28D2461650418635878A5C91E49F47586ECF75F2B0CBB94E8971120000000000000000000000000000000000000000000000000000000000000000
# Ouput:
# 019b5c24d58f5d6c3483f13629fe21528c23fed5bd4342f2cc56d2b39b889cee
```
