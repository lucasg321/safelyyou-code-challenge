# SafelyYou Coding Challenge

### Steps to run
1. docker build -t go-api .
2. docker run -p 6733:6733 go-api


## Discussion
### How long did you spend working on the problem? What did you find to be the most difficult part?
It took me around 1hr and 30 minutes to write the program. The most difficult part for me was ensuring all endpoints 
on the api matched what the device simulator was expecting. For example, returning the correct codes 204 and 
not 200, in addition to the correct variable types, like ensuring the upload_time was int64 to prevent possible 
overflow, and ensuring avg_upload_time was in the correct format to match what it is expecting. Some of these can only
be found by running the device simulator and examining its output, which meant there was some trial and error needed 
to get that to match.

### How would you modify your data model or code to account for more kinds of metrics?
The DeviceStats struct can easily be modified to hold other metrics if needed. After modifying DeviceStats, either 
new endpoints must be made to take in the new data, or the existing ones can be modified to parse the request
bodies as needed and store the retrieved data in the device map.   

### Discuss your solution’s runtime complexity
GET /heartbeat - This endpoint's time complexity is O(1) constant time, as it is simply incrementing a 
heartbeat counter, and storing the first and last heartbeat.

POST /stats - This endpoint's time complexity is O(1) constant time, as it is simply storing a value in a map/array.

GET /stats -  This endpoint's time complexity is O(n) where n is the total number of uploads for the device, as it 
loops through each device's upload to find the average upload time. It is possible to reduce this time complexity to 
O(1) by keeping a running avg of the upload time for each device, instead of using an Uploads array.

The space complexity for the program is O(n*m) where n is the amount of devices and m is the amount of uploads. It 
is possible to reduce the space complexity of the program to O(n) (n = # of devices) by keeping a running average of
each upload time per device, instead of caclulating it in GET /stats by looping through an Uploads array.

## Thoughts and Improvements
In a production grade application the file structure/layout should be updated to separate the functions of the api, 
to improve readability and code collaboration. For example, the model definitions should be in their own file and 
directory. The accessing of the model or database would be in its own file and directory as well. The routes should 
have their own file too. And lastly, the request handling logic should be its own file and directory. Ultimately, 
I would update this project to look something like this:
```
safelyyou-go-api/
├── cmd/
│   └── api/
│       └── main.go
├── pkg/
│   ├── models/
│   │   └── device.go
│   ├── database/
│   │   └── local.go
│   ├── handlers/
│   │   └── heartbeatHandler.go
│   │   └── uploadStatHandler.go
│   │   └── getStatsHandler.go
│   └── utils/
│       └── logger.go
├── api/
│   └── openapi.yaml
├── test/
│   └── api_test.go
└── go.mod
└── Dockerfile
```

Currently logging is setup for debugging purposes, with each endpoint being logged and the request body. In production
these things will still want to be logged, although it would probably be best to use a commong logger function to log
the request body, in addition to logging errors, where the body or inputs are incorrect. Additionally, we would want 
to log users, timestamps and thread/trace id.

Obviously, in production a database should be used for storing such data for devices.  
