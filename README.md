Project Overview

This project implements a Privacy Information Retrieval (PIR) scheme that combines Threshold Secret Sharing (TSS) technology.
Project Structure
Core Functional Modules

    pir_sss_map_test.go - Core algorithm test script

    graph/ - Road network data processing scripts directory

        Contains data preprocessing and analysis tools

        Preprocessed data files need to be manually downloaded and placed in this directory

Data Files Description
Large File Data Download

Due to the large size of preprocessed data files, please download from the following link:
Data File Download Link: [https://pan.baidu.com/s/1u2f2csiUGGnkqW4Ul0MUrw?pwd=kquu]
Data Placement Instructions

After downloading and extracting the data files, please place them in the graph/ directory:
Project Root/
└── graph/
    ├── Data processing script files
    └── Downloaded data files
Environment Configuration and Running Guide
Prerequisites

    OpenSSL Environment Configuration

        Must install and configure the OpenSSL environment

        Ensure OpenSSL executables are included in the system path
Test Running Steps

    Data Preparation
    bash

    # 1. Download data files from the specified link
    # 2. Extract the downloaded files
    # 3. Move extracted files to the graph/ directory

    Run Tests
    bash

    # Enter pir directory
    cd pir

    # Execute tests
    go test -run TestSSMap
Parameter Configuration

The test supports adjustment of the following parameters:

    Number of nodes

    Number of servers

Parameter configuration location: Relevant configuration items in the pir_sss_map_test.go file
This project has referenced and used code from other open-source repositories during development. We sincerely thank the relevant authors.
https://github.com/SinglePass712/Submission
https://github.com/onbit-uchenik/shamir_secret_share.git
