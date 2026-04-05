Feature: API Upload CSV batch
  In order to process batch transfers
  As an API client
  I need to upload a CSV file and have it stored in the database as PENDING

  Scenario: Uploading a valid CSV file
    Given the database is clear
    When I send a POST request to "/upload" with the CSV file:
      """
      amount, accountNumber, mnoCode, clientCode
      150.0, ACT-100, SAFARICOM, CLT-01
      300.0, ACT-200, AIRTEL, CLT-02
      """
    Then the response status code should be 200
    And the database should contain 2 transfer records with status "PENDING"
