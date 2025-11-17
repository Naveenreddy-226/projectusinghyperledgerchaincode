package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// Certificate holds data for an academic credential
type Certificate struct {
	ID          string `json:"id"`
	Student     string `json:"student"`
	Course      string `json:"course"`
	University  string `json:"university"`
	IssueDate   string `json:"issueDate"`
	Grade       string `json:"grade"`
	Status      string `json:"status"` // valid / revoked
	IssuedBy    string `json:"issuedBy"`
}

// SmartContract provides the functions
type SmartContract struct {
	contractapi.Contract
}

// InitLedger adds sample data
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	samples := []Certificate{
		{ID: "CERT1", Student: "Alice", Course: "B.Tech CSE", University: "ABC University", IssueDate: "2023-05-10", Grade: "A", Status: "valid", IssuedBy: "Registrar"},
		{ID: "CERT2", Student: "Bob", Course: "MBA", University: "XYZ University", IssueDate: "2022-09-15", Grade: "B+", Status: "valid", IssuedBy: "Controller"},
	}
	for _, c := range samples {
		data, _ := json.Marshal(c)
		if err := ctx.GetStub().PutState(c.ID, data); err != nil {
			return err
		}
	}
	return nil
}

// CreateCertificate issues a new certificate
func (s *SmartContract) CreateCertificate(ctx contractapi.TransactionContextInterface,
	id, student, course, university, issueDate, grade, issuedBy string) error {

	exists, _ := s.CertificateExists(ctx, id)
	if exists {
		return fmt.Errorf("certificate %s already exists", id)
	}
	cert := Certificate{
		ID: id, Student: student, Course: course, University: university,
		IssueDate: issueDate, Grade: grade, Status: "valid", IssuedBy: issuedBy,
	}
	data, _ := json.Marshal(cert)
	return ctx.GetStub().PutState(id, data)
}

// QueryCertificate returns one certificate
func (s *SmartContract) QueryCertificate(ctx contractapi.TransactionContextInterface, id string) (*Certificate, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("certificate %s not found", id)
	}
	var cert Certificate
	_ = json.Unmarshal(data, &cert)
	return &cert, nil
}

// VerifyCertificate checks status
func (s *SmartContract) VerifyCertificate(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	cert, err := s.QueryCertificate(ctx, id)
	if err != nil {
		return "", err
	}
	if cert.Status == "valid" {
		return fmt.Sprintf("Certificate %s is authentic", id), nil
	}
	return fmt.Sprintf("Certificate %s is revoked", id), nil
}

// RevokeCertificate marks revoked
func (s *SmartContract) RevokeCertificate(ctx contractapi.TransactionContextInterface, id string) error {
	cert, err := s.QueryCertificate(ctx, id)
	if err != nil {
		return err
	}
	cert.Status = "revoked"
	data, _ := json.Marshal(cert)
	return ctx.GetStub().PutState(id, data)
}

// GetAllCertificates lists all
func (s *SmartContract) GetAllCertificates(ctx contractapi.TransactionContextInterface) ([]*Certificate, error) {
	it, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var results []*Certificate
	for it.HasNext() {
		res, _ := it.Next()
		var cert Certificate
		_ = json.Unmarshal(res.Value, &cert)
		results = append(results, &cert)
	}
	return results, nil
}

// CertificateExists helper
func (s *SmartContract) CertificateExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func main() {
	cc, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(err)
	}
	if err := cc.Start(); err != nil {
		panic(err)
	}
}
