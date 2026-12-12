Feature: The story or rule this file illustrates

  Background:
    Given …

  @tag
  Scenario: An example, stating the expected behaviour
    Given the Application "name" in namespace "ns" with the components:
      | component | type | image | replicas |
      | …         | …    | …     | …        |
    When the Application is reconciled
    Then the namespace "ns" contains the Deployments:
      | name | image | replicas | owner              |
      | …    | …     | …        | Application/name   |

  Scenario: An example where a whole manifest reads better
    Given the Application:
      """yaml
      apiVersion: katamaran.io/v1alpha1
      kind: Application
      metadata:
        name: name
      spec:
        components: []
      """
    When the Application is reconciled
    Then …
