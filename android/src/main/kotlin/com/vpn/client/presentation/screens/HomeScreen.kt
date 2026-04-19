package com.vpn.client.presentation.screens

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

@Composable
fun HomeScreen(
    onConnectClick: () -> Unit,
    onDisconnectClick: () -> Unit,
    isConnected: Boolean = false,
    isConnecting: Boolean = false
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        // Status Card
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .padding(bottom = 24.dp),
            elevation = CardDefaults.cardElevation(defaultElevation = 4.dp)
        ) {
            Column(
                modifier = Modifier.padding(24.dp),
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                // Status Icon
                Box(
                    modifier = Modifier
                        .size(80.dp)
                        .clip(RoundedCornerShape(40.dp))
                        .background(
                            if (isConnected) Color.Green 
                            else if (isConnecting) Color.Orange 
                            else Color.Gray
                        ),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = if (isConnected) "✓" 
                        else if (isConnecting) "⟳" 
                        else "○",
                        color = Color.White,
                        fontSize = 32.sp,
                        fontWeight = FontWeight.Bold
                    )
                }
                
                Spacer(modifier = Modifier.height(16.dp))
                
                // Status Text
                Text(
                    text = when {
                        isConnected -> "Connected"
                        isConnecting -> "Connecting..."
                        else -> "Disconnected"
                    },
                    style = MaterialTheme.typography.headlineSmall,
                    color = MaterialTheme.colorScheme.onSurface
                )
            }
        }
        
        Spacer(modifier = Modifier.height(32.dp))
        
        // Connect/Disconnect Button
        Button(
            onClick = if (isConnected) onDisconnectClick else onConnectClick,
            modifier = Modifier
                .fillMaxWidth()
                .height(56.dp),
            enabled = !isConnecting,
            colors = ButtonDefaults.buttonColors(
                containerColor = if (isConnected) 
                    MaterialTheme.colorScheme.error 
                else MaterialTheme.colorScheme.primary
            )
        ) {
            Text(
                text = if (isConnected) "Disconnect" else "Connect",
                fontSize = 16.sp,
                fontWeight = FontWeight.Medium
            )
        }
    }
}
