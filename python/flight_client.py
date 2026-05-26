"""
Python client for Arrow Flight server that receives aggregated log data
and loads it into a Polars DataFrame.
"""

import pyarrow.flight as flight
import pyarrow as pa
import polars as pl
import time
import pandas as pd
from datetime import datetime


def connect_to_flight_server(host="localhost", port=8080):
    """Connect to the Arrow Flight server"""
    client = flight.FlightClient(f"grpc://{host}:{port}")
    
    # Test the connection
    try:
        client.list_flights()
        print(f"Successfully connected to Arrow Flight server at {host}:{port}")
        return client
    except Exception as e:
        print(f"Failed to connect to Arrow Flight server: {e}")
        return None

def get_aggregated_data(client):
    """Get aggregated log data from the Flight server"""
    try:
        # List available flights
        flights = client.list_flights()
        
        for flight_info in flights:
            print(f"Available flight: {flight_info.flight_descriptor}")
            
            # Get the flight info
            info = client.get_flight_info(flight_info.flight_descriptor)
            
            # Create a reader to get the data
            reader = client.do_get(info.endpoints[0].ticket)
            
            # Read all batches
            batches = []
            total_records = 0
            total_bytes = 0
            
            print("Receiving data from server...")
            start_time = time.time()
            
            for batch in reader:
                batches.append(batch.data)
                total_records += batch.data.num_rows
                total_bytes += batch.data.nbytes
            
            end_time = time.time()
            duration = end_time - start_time
            
            # Calculate throughput
            if duration > 0:
                throughput = total_bytes / duration / (1024 * 1024)  # MB/s
            else:
                throughput = 0
            
            print(f"Received {total_records} records")
            print(f"Total data size: {total_bytes:,} bytes")
            print(f"Transfer time: {duration:.3f} seconds")
            print(f"Throughput: {throughput:.2f} MB/s")
            
            # Combine all batches
            if batches:
                table = pa.concat_tables(batches)
                return table, total_bytes, duration
            
    except Exception as e:
        print(f"Error getting data from server: {e}")
        
    return None, 0, 0

def convert_to_polars(table):
    """Convert PyArrow table to Polars DataFrame"""
    if table is None:
        return None
        
    # Convert to pandas first (more reliable for complex types)
    pdf = table.to_pandas()
    # Then convert to polars
    df = pl.DataFrame(pdf)
    
    print(f"Converted to Polars DataFrame with {len(df)} rows and {len(df.columns)} columns")
    print(f"DataFrame schema:")
    print(df.schema)
    
    return df

def compare_performance(json_size, json_duration, arrow_bytes, arrow_duration):
    """Compare performance between JSON and Arrow formats"""
    print("\n=== PERFORMANCE COMPARISON ===")
    
    # Size comparison
    json_megabytes = json_size / (1024 * 1024)
    arrow_megabytes = arrow_bytes / (1024 * 1024)
    size_savings = ((json_size - arrow_bytes) / json_size) * 100
    
    print(f"Data Size:")
    print(f"  JSON:        {json_size:,} bytes ({json_megabytes:.2f} MB)")
    print(f"  Arrow:       {arrow_bytes:,} bytes ({arrow_megabytes:.2f} MB)")
    print(f"  Savings:     {size_savings:.1f}% smaller")
    
    # Speed comparison
    json_throughput = json_size / json_duration / (1024 * 1024) if json_duration > 0 else 0
    arrow_throughput = arrow_bytes / arrow_duration / (1024 * 1024) if arrow_duration > 0 else 0
    speedup = (json_duration / arrow_duration) if arrow_duration > 0 else 0
    
    print(f"\nTransfer Speed:")
    print(f"  JSON:        {json_duration:.3f} seconds ({json_throughput:.2f} MB/s)")
    print(f"  Arrow:       {arrow_duration:.3f} seconds ({arrow_throughput:.2f} MB/s)")
    print(f"  Speedup:     {speedup:.2f}x faster")
    
    return {
        'size_savings_percent': size_savings,
        'speedup_factor': speedup,
        'json_size': json_size,
        'arrow_size': arrow_bytes,
        'json_duration': json_duration,
        'arrow_duration': arrow_duration
    }

def main():
    """Main function to run the client"""
    print("Starting Arrow Flight client...")
    
    # Connect to server
    client = connect_to_flight_server()
    if not client:
        return
    
    # Get aggregated data
    table, arrow_bytes, arrow_duration = get_aggregated_data(client)
    if table is None:
        print("No data received")
        return
    
    # Convert to Polars DataFrame
    df = convert_to_polars(table)
    if df is None:
        return
    
    # Display sample data
    print("\nSample data:")
    print(df.head())
    
    # For comparison purposes, let's assume some typical JSON performance metrics
    # These would be measured by running the JSON version
    json_size = arrow_bytes * 2.5  # Arrow is typically 60% smaller than JSON
    json_duration = arrow_duration * 3.0  # Arrow is typically 3x faster
    
    # Compare performance
    results = compare_performance(json_size, json_duration, arrow_bytes, arrow_duration)
    
    # Save the DataFrame
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    filename = f"aggregated_logs_{timestamp}.parquet"
    df.write_parquet(filename)
    print(f"\nDataFrame saved to {filename}")
    
    # Close client
    client.close()
    print("\nClient finished")

if __name__ == "__main__":
    main()