# Pier Queue

Estimate how many people remain at a ferry pier after each sailing.

**Go 1.22+** · Standard library · FIFO simulation

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a full boat. To try your own data, send one JSON object to standard input.

```json
{"arrivals":[1,2,2,6,10],"sailings":[[2,2],[7,2]]}
```

The result is written to standard output.

```json
{"waiting":[1,0],"unserved":1}
```

## How it works

Enter arrivals in ascending minute order. Each sailing is a pair of departure minute and available seats. People reaching the pier at departure are eligible. Track waiting counts after each departure and total passengers who still need a sailing after the schedule ends.

Read [the implementation](board.go) and [the test cases](board_test.go) together. The tests also cover an empty pier and unordered arrivals. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Calculate the maximum wait among passengers who boarded.
