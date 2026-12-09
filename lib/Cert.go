// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package lib

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// CertMetaData contains all meta data concerning the Cert contract.
var CertMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"course\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"grade\",\"type\":\"string\"}],\"name\":\"Issued\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"Certificates\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"course\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"grade\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"date\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_course\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_grade\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_date\",\"type\":\"string\"}],\"name\":\"issue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "Cert",
	Bin: "0x6080604052348015600e575f5ffd5b50335f5f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550610b448061005b5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c80639622c83614610038578063d1e7be261461006b575b5f5ffd5b610052600480360381019061004d919061046a565b610087565b6040516100629493929190610505565b60405180910390f35b61008560048036038101906100809190610690565b6102cb565b005b6001602052805f5260405f205f91509050805f0180546100a6906107a4565b80601f01602080910402602001604051908101604052809291908181526020018280546100d2906107a4565b801561011d5780601f106100f45761010080835404028352916020019161011d565b820191905f5260205f20905b81548152906001019060200180831161010057829003601f168201915b505050505090806001018054610132906107a4565b80601f016020809104026020016040519081016040528092919081815260200182805461015e906107a4565b80156101a95780601f10610180576101008083540402835291602001916101a9565b820191905f5260205f20905b81548152906001019060200180831161018c57829003601f168201915b5050505050908060020180546101be906107a4565b80601f01602080910402602001604051908101604052809291908181526020018280546101ea906107a4565b80156102355780601f1061020c57610100808354040283529160200191610235565b820191905f5260205f20905b81548152906001019060200180831161021857829003601f168201915b50505050509080600301805461024a906107a4565b80601f0160208091040260200160405190810160405280929190818152602001828054610276906107a4565b80156102c15780601f10610298576101008083540402835291602001916102c1565b820191905f5260205f20905b8154815290600101906020018083116102a457829003601f168201915b5050505050905084565b5f5f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610359576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016103509061081e565b60405180910390fd5b60405180608001604052808581526020018481526020018381526020018281525060015f8781526020019081526020015f205f820151815f01908161039e91906109ed565b5060208201518160010190816103b491906109ed565b5060408201518160020190816103ca91906109ed565b5060608201518160030190816103e091906109ed565b509050507fc7fc4858662996e8fe091a9941384ab745bfc51199d7c0a5e45a791ff945993c83868460405161041793929190610acb565b60405180910390a15050505050565b5f604051905090565b5f5ffd5b5f5ffd5b5f819050919050565b61044981610437565b8114610453575f5ffd5b50565b5f8135905061046481610440565b92915050565b5f6020828403121561047f5761047e61042f565b5b5f61048c84828501610456565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f6104d782610495565b6104e1818561049f565b93506104f18185602086016104af565b6104fa816104bd565b840191505092915050565b5f6080820190508181035f83015261051d81876104cd565b9050818103602083015261053181866104cd565b9050818103604083015261054581856104cd565b9050818103606083015261055981846104cd565b905095945050505050565b5f5ffd5b5f5ffd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6105a2826104bd565b810181811067ffffffffffffffff821117156105c1576105c061056c565b5b80604052505050565b5f6105d3610426565b90506105df8282610599565b919050565b5f67ffffffffffffffff8211156105fe576105fd61056c565b5b610607826104bd565b9050602081019050919050565b828183375f83830152505050565b5f61063461062f846105e4565b6105ca565b9050828152602081018484840111156106505761064f610568565b5b61065b848285610614565b509392505050565b5f82601f83011261067757610676610564565b5b8135610687848260208601610622565b91505092915050565b5f5f5f5f5f60a086880312156106a9576106a861042f565b5b5f6106b688828901610456565b955050602086013567ffffffffffffffff8111156106d7576106d6610433565b5b6106e388828901610663565b945050604086013567ffffffffffffffff81111561070457610703610433565b5b61071088828901610663565b935050606086013567ffffffffffffffff81111561073157610730610433565b5b61073d88828901610663565b925050608086013567ffffffffffffffff81111561075e5761075d610433565b5b61076a88828901610663565b9150509295509295909350565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f60028204905060018216806107bb57607f821691505b6020821081036107ce576107cd610777565b5b50919050565b7f4163636573732044656e696564000000000000000000000000000000000000005f82015250565b5f610808600d8361049f565b9150610813826107d4565b602082019050919050565b5f6020820190508181035f830152610835816107fc565b9050919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026108987fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8261085d565b6108a2868361085d565b95508019841693508086168417925050509392505050565b5f819050919050565b5f6108dd6108d86108d384610437565b6108ba565b610437565b9050919050565b5f819050919050565b6108f6836108c3565b61090a610902826108e4565b848454610869565b825550505050565b5f5f905090565b610921610912565b61092c8184846108ed565b505050565b5f5b82811015610952576109475f828401610919565b600181019050610933565b505050565b601f8211156109a557828211156109a4576109718161083c565b61097a8361084e565b6109838561084e565b6020861015610990575f90505b80830161099f82840382610931565b505050505b5b505050565b5f82821c905092915050565b5f6109c55f19846008026109aa565b1980831691505092915050565b5f6109dd83836109b6565b9150826002028217905092915050565b6109f682610495565b67ffffffffffffffff811115610a0f57610a0e61056c565b5b610a1982546107a4565b610a24828285610957565b5f60209050601f831160018114610a55575f8415610a43578287015190505b610a4d85826109d2565b865550610ab4565b601f198416610a638661083c565b5f5b82811015610a8a57848901518255600182019150602085019450602081019050610a65565b86831015610aa75784890151610aa3601f8916826109b6565b8355505b6001600288020188555050505b505050505050565b610ac581610437565b82525050565b5f6060820190508181035f830152610ae381866104cd565b9050610af26020830185610abc565b8181036040830152610b0481846104cd565b905094935050505056fea264697066735822122047d81b9129eb302574b7ff42dbb354eac3130fa3bc12b603b5d6ade57188f3a664736f6c63430009000033",
}

// Cert is an auto generated Go binding around an Ethereum contract.
type Cert struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *Cert) GetABI() abi.ABI {
	return c.abi
}

// NewCert creates a new instance of Cert.
func NewCert() *Cert {
	parsed, err := CertMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &Cert{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *Cert) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackCertificates is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9622c836.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function Certificates(uint256 ) view returns(string name, string course, string grade, string date)
func (cert *Cert) PackCertificates(arg0 *big.Int) []byte {
	enc, err := cert.abi.Pack("Certificates", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCertificates is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9622c836.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function Certificates(uint256 ) view returns(string name, string course, string grade, string date)
func (cert *Cert) TryPackCertificates(arg0 *big.Int) ([]byte, error) {
	return cert.abi.Pack("Certificates", arg0)
}

// CertificatesOutput serves as a container for the return parameters of contract
// method Certificates.
type CertificatesOutput struct {
	Name   string
	Course string
	Grade  string
	Date   string
}

// UnpackCertificates is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9622c836.
//
// Solidity: function Certificates(uint256 ) view returns(string name, string course, string grade, string date)
func (cert *Cert) UnpackCertificates(data []byte) (CertificatesOutput, error) {
	out, err := cert.abi.Unpack("Certificates", data)
	outstruct := new(CertificatesOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Name = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.Course = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Grade = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.Date = *abi.ConvertType(out[3], new(string)).(*string)
	return *outstruct, nil
}

// PackIssue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1e7be26.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function issue(uint256 _id, string _name, string _course, string _grade, string _date) returns()
func (cert *Cert) PackIssue(id *big.Int, name string, course string, grade string, date string) []byte {
	enc, err := cert.abi.Pack("issue", id, name, course, grade, date)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIssue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1e7be26.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function issue(uint256 _id, string _name, string _course, string _grade, string _date) returns()
func (cert *Cert) TryPackIssue(id *big.Int, name string, course string, grade string, date string) ([]byte, error) {
	return cert.abi.Pack("issue", id, name, course, grade, date)
}

// CertIssued represents a Issued event raised by the Cert contract.
type CertIssued struct {
	Course string
	Id     *big.Int
	Grade  string
	Raw    *types.Log // Blockchain specific contextual infos
}

const CertIssuedEventName = "Issued"

// ContractEventName returns the user-defined event name.
func (CertIssued) ContractEventName() string {
	return CertIssuedEventName
}

// UnpackIssuedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Issued(string course, uint256 id, string grade)
func (cert *Cert) UnpackIssuedEvent(log *types.Log) (*CertIssued, error) {
	event := "Issued"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != cert.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CertIssued)
	if len(log.Data) > 0 {
		if err := cert.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range cert.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}
