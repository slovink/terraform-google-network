
@Library('slovink-terratest@v1') _

terratestPipeline(
    testProject               : 'pinnacles-data-center',

    unitCredentialsId         : 'gcp-terratest-readonly',
    integrationCredentialsId  : 'gcp-terratest-int',

    integrationTimeoutMin     : 90,
    lockLabel                 : 'gcp-terratest-slot',

    podTemplate               : 'terratest',
    slackChannel              : '#infra-ci',

    // E2E stage: runs test/e2e (when it exists) on release tags and nightly
    e2eTimeoutMin             : 30

    // External full-stack E2E job, triggered after a release-tag build. Off until that job exists:
    // add a comma above and: e2eJob : 'slovink/terraform-google-e2e/main'
)